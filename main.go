package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/mdp/qrterminal/v3"
	"github.com/rs/zerolog"
	"go.mau.fi/mautrix-signal/pkg/libsignalgo"
	"go.mau.fi/mautrix-signal/pkg/signalmeow"
	"go.mau.fi/mautrix-signal/pkg/signalmeow/events"
	signalpb "go.mau.fi/mautrix-signal/pkg/signalmeow/protobuf"
	"go.mau.fi/mautrix-signal/pkg/signalmeow/store"
	"go.mau.fi/util/dbutil"
	"google.golang.org/protobuf/proto"
	_ "modernc.org/sqlite"
)

func eventHandler(evt events.SignalEvent) bool {
	switch e := evt.(type) {
	case *events.ChatEvent:
		if dm, ok := e.Event.(*signalpb.DataMessage); ok {
			fmt.Printf("[%s] %s\n", e.Info.ChatID, dm.GetBody())
		}
	default:
		fmt.Printf("event: %T\n", evt)
	}
	return true
}

func pair(ctx context.Context, container *store.Container) (*store.Device, error) {
	provChan := signalmeow.PerformProvisioning(ctx, container, "signalmeow-cli", false)
	for resp := range provChan {
		if resp.Err != nil {
			return nil, resp.Err
		}
		switch resp.State {
		case signalmeow.StateProvisioningError:
			return nil, fmt.Errorf("provisioning error")
		case signalmeow.StateProvisioningURLReceived:
			fmt.Fprintln(os.Stderr, "Scan this QR code in Signal > Linked Devices:")
			qrterminal.Generate(resp.ProvisioningURL, qrterminal.L, os.Stderr)
		case signalmeow.StateProvisioningDataReceived:
			return container.DeviceByACI(ctx, resp.ProvisioningData.ACI)
		}
	}
	return nil, fmt.Errorf("provisioning channel closed unexpectedly")
}

func main() {
	log := zerolog.New(os.Stderr).With().Timestamp().Logger()
	ctx := log.WithContext(context.Background())

	db, err := dbutil.NewWithDialect("file:signalmeow.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(3000)&_pragma=journal_mode(WAL)", "sqlite")
	if err != nil {
		log.Fatal().Err(err).Msg("failed to open database")
	}
	container := store.NewStore(db, dbutil.ZeroLogger(log.With().Str("db_section", "signalmeow").Logger()))
	if err := container.Upgrade(ctx); err != nil {
		log.Fatal().Err(err).Msg("failed to upgrade database")
	}

	devices, err := container.GetAllDevices(ctx)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load devices")
	}

	var device *store.Device
	if len(devices) == 0 {
		device, err = pair(ctx, container)
		if err != nil {
			log.Fatal().Err(err).Msg("pairing failed")
		}
	} else {
		device = devices[0]
	}

	client := signalmeow.NewClient(device, log, eventHandler)
	if !client.IsLoggedIn() {
		log.Fatal().Msg("device is not logged in; delete signalmeow.db and re-pair")
	}
	log.Info().Msgf("our ACI is %v", client.Store.ACI)

	statusChan, err := client.StartReceiveLoops(ctx)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to start receive loops")
	}

	stdinChan := make(chan string)
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			stdinChan <- scanner.Text()
		}
		if err := scanner.Err(); err != nil {
			log.Error().Err(err).Msg("stdin read error")
		}
		close(stdinChan)
	}()

	for {
		select {
		case status, ok := <-statusChan:
			if !ok {
				return
			}
			switch status.Event {
			case signalmeow.SignalConnectionEventConnected:
				log.Info().Msg("connected")
			case signalmeow.SignalConnectionEventDisconnected:
				log.Info().Msg("disconnected")
			case signalmeow.SignalConnectionEventLoggedOut:
				log.Fatal().Msg("logged out — delete signalmeow.db and re-pair")
			case signalmeow.SignalConnectionEventError:
				log.Error().Err(status.Err).Msg("connection error")
			case signalmeow.SignalConnectionEventFatalError:
				log.Fatal().Err(status.Err).Msg("fatal connection error")
			}
		case line, ok := <-stdinChan:
			if !ok {
				return
			}
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			timestamp := uint64(time.Now().UnixMilli())
			dm := &signalpb.DataMessage{
				Timestamp: &timestamp,
				Body:      proto.String(line),
			}
			content := signalmeow.WrapDataMessage(dm)
			recipient := libsignalgo.NewACIServiceID(client.Store.ACI)
			result := client.SendMessage(ctx, recipient, content)
			if result.WasSuccessful {
				log.Info().Msg("message sent")
			} else {
				log.Error().Err(result.Error).Msg("failed to send message")
			}
		}
	}
}

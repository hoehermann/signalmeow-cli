package main

import (
	"context"
	"fmt"
	"os"

	"github.com/rs/zerolog"
	"go.mau.fi/mautrix-signal/pkg/signalmeow"
	"go.mau.fi/mautrix-signal/pkg/signalmeow/store"
	"go.mau.fi/util/dbutil"
	_ "modernc.org/sqlite"
)

func main() {
	log := zerolog.New(os.Stdout)
	ctx := context.Background()
	ctx = log.WithContext(ctx)
	db, err := dbutil.NewWithDialect("file:signalmeow.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(3000)&_pragma=journal_mode(WAL)", "sqlite")
	if err != nil {
		log.Err(err).Msg("failed to connect to database")
		return
	}
	container := store.NewStore(db, dbutil.ZeroLogger(log.With().Str("db_section", "signalmeow").Logger()))
	container.Upgrade(ctx)
	provChan := signalmeow.PerformProvisioning(ctx, container, "signalmeow-cli", false)
	for {
		resp := <-provChan
		if resp.Err != nil {
			log.Err(resp.Err)
		} else if resp.State == signalmeow.StateProvisioningError {
			log.Info().Msg("pairing: error state")
			break
		} else if resp.State == signalmeow.StateProvisioningURLReceived {
			log.Info().Msgf("pairing: %#v", resp)
			fmt.Println(resp.ProvisioningURL)
		} else {
			log.Info().Msgf("pairing: %#v", resp)
		}
	}
}

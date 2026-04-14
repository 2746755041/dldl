package main

import (
	"fmt"
	"os"

	"dldlserver/internal/platform/persistence"
	"dldlserver/internal/state"
)

func main() {
	dbPath := os.Getenv("DLDL_DB_PATH")
	if dbPath == "" {
		dbPath = "run/localstack.db"
	}

	store, err := persistence.NewSQLiteStore(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open sqlite store failed: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		_ = store.Close()
	}()

	gameState := state.NewWithStorage(store)
	player, created := gameState.Login(1, "local_tester")
	if len(gameState.ChatHistory()) == 0 {
		_, _ = gameState.AddChat("local_tester", state.ChatMessage{
			ChatType: 1,
			Strings:  []string{"欢迎来到本地服，世界频道联调已开启。"},
		})
	}
	fmt.Printf("seeded account=%s created=%t player_id=%d name=%s level=%d mails=%d db=%s\n",
		player.Account, created, player.PlayerID, player.Name, player.Level, len(player.Mails), dbPath)
}

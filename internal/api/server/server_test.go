package server_test

import (
	"testing"

	"github.com/juniorpen01/pokedex/internal/api/server"
)

func TestServer(t *testing.T) {
	server.CreateAndRun()
}

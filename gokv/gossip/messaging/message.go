package messaging

import (
	"log"

	"github.com/gorilla/websocket"
	"github.com/jnnkrdb/gokv/gossip/functions"
)

type WsRequest struct {
	// the initiator is the one starting the command chain
	Initiator string `json:"initiator"`

	// the uid creates a chain to identify a specific request
	RequestUID string `json:"reqid"`

	// the reqcommand contains the actual command that should
	// be executed
	RequestCommand RequestCommand `json:"reqc"`

	// [OPTIONAL] contains additional load for the command, if required
	Load []byte `json:"load"`
}

// handle the webrequest
func (ws WsRequest) Handle(hostUid string, c *websocket.Conn) {

	log.Printf("[INF][%s] received request from [%s]: [%s]\n", hostUid, ws.Initiator, ws.RequestCommand.String())

	switch ws.RequestCommand {

	case RC_SyncStorage: // --------------------------------- sync storage
		functions.SyncStorage(ws.Load)
		break

	default: // ------------------------------------------------------- default

		log.Printf("[WRN][%s] received unallowed request command from [%s]: %s\n", hostUid, ws.Initiator, ws.RequestCommand)
		break
	}
}

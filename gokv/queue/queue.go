package queue

import (
	"github.com/gorilla/websocket"
	"github.com/jnnkrdb/gokv/conf"
	"github.com/jnnkrdb/gokv/gossip/messaging"
)

type RequestChain struct {
	HostUID string
	C       *websocket.Conn
	WS      messaging.WsRequest
	Done    bool
	Fnc     func()
}

// stores the current requests in a map -> map[req-uid]*requestinfos
var openRequests = make(map[string]*RequestChain)

// add a webrequest to the chain of requests, which should be cleared
func AddRequestToChain(hostuid string, c *websocket.Conn, ws messaging.WsRequest, fnc func()) {

	if _, ok := openRequests[ws.RequestUID]; !ok {
		conf.Log.Info("received new request for queue", "request-uid", ws.RequestUID)

		openRequests[ws.RequestUID] = &RequestChain{
			HostUID: hostuid,
			C:       c,
			WS:      ws,
			Done:    false,
			Fnc:     fnc,
		}
	}

	for ruid, rc := range openRequests {
		conf.Log.Debug("requestchain item", "request-uid", ruid, "request-chain", *rc)

	}
}

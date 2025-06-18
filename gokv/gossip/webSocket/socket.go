package websocket

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/jnnkrdb/gokv/conf"
	"github.com/jnnkrdb/gokv/conf/healthz"
)

var (
	upgrader = websocket.Upgrader{}

	wsRouter *mux.Router = mux.NewRouter()
)

func RunWS() {

	conf.Log.Info("starting websocket endpoint", "port", conf.GOSSIP_PORT)

	// handle the connections api
	wsRouter.HandleFunc("/api/v1/connections", func(w http.ResponseWriter, r *http.Request) {

		// adding the own node to the list, since the self-node does
		// not have a websocket connection to itself
		var list = []string{conf.SELF_NAME}

		// range over the existing connections and add them to the
		// nodes list
		// these connections should be active
		for n := range Connections {

			list = append(list, n)
		}

		// parse as json and send
		if err := json.NewEncoder(w).Encode(NodePool{Nodes: list}); err != nil {

			conf.Log.Warn("couldn't parse list to json",
				"list", list,
				"error", err,
			)

			http.Error(w, "couldn't parse list to json", http.StatusInternalServerError)
		}

	}).Methods("GET", "OPTIONS")

	// handle the websocket registration
	wsRouter.HandleFunc(WebsocketPath, func(w http.ResponseWriter, r *http.Request) {

		conf.Log.Debug("received headers",
			"request-url", r.URL.String(),
			"headers", r.Header,
		)

		// upgrade the connection to a websocket
		if c, err := upgrader.Upgrade(w, r, WsHeader); err != nil {

			conf.Log.Warn("error upgrading to websocket conn",
				"request-url", r.URL.String(),
				"error", err,
			)

		} else {

			go HandleWebSocketConnection(r.Header.Get("gokv-node"), c)
		}
	})

	healthz.RemoveUnreadyRoutine(healthz.Routine_WsApi)

	if err := http.ListenAndServe(fmt.Sprintf(":%d", conf.GOSSIP_PORT), wsRouter); err != nil {
		healthz.AddUnreadyRoutine(healthz.Routine_WsApi)
		conf.Log.Error("fatal error with websocket", "error", err)
	}
}

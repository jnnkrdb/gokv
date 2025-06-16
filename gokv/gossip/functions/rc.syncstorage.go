package functions

import (
	"encoding/json"
	"log"
)

type SyncStorageLoad struct {
	Sync   uint   `json:"s"`
	Bucket string `json:"b"`
	Key    string `json:"k"`
	Value  string `json:"v"`
}

const (
	SyncStorageLoad_Sync_Write  uint = 1
	SyncStorageLoad_Sync_Delete uint = 2
)

func SyncStorage(load []byte) func() {

	return func() {

		var syncload SyncStorageLoad
		if err := json.Unmarshal(load, &syncload); err != nil {
			log.Printf("[ERR] error parsing bytes into struct: %v\n", err)
			return
		}

		log.Printf("[INF] starting syncstorage request\n")

	}
}

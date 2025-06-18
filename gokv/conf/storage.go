package conf

import (
	"os"

	"github.com/jnnkrdb/gokv/conf/healthz"
	"github.com/jnnkrdb/gokv/storage"
	"github.com/jnnkrdb/gokv/storage/cachestorage"
)

// the actual reference for the storage backend
var STORAGE storage.Storage

// initialize the storage and load it into the cache
func LoadStorage() {

	Log.Info("loading storage backend", "storageType", NC.Storage.Type)

	switch NC.Storage.Type {

	case "cache":
		STORAGE = cachestorage.CreateCacheStorage()

	default:
		Log.Error("the configuration for the storage is not valid. you have to decide which implementation to use.")
		os.Exit(1)
	}

	healthz.RemoveUnreadyRoutine(healthz.Routine_Storage)
}

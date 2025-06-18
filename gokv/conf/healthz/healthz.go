package healthz

import (
	"net/http"
)

var (
	// determines, if a specific routine of the app is ready to handle requests
	// if any routine is not ready, the answer will be not ok
	unreadyRoutines = make(map[string]bool)
)

// add a routine which is not ready to serve
func AddUnreadyRoutine(routine string) {
	unreadyRoutines[routine] = true
}

// remove a routine which is no longer unready to serve
func RemoveUnreadyRoutine(routine string) {
	delete(unreadyRoutines, routine)
}

// handle readiness requests
func CheckReadyRoutines(w http.ResponseWriter, r *http.Request) {

	if len(unreadyRoutines) != 0 {
		http.Error(w, "some routines are not ready", http.StatusServiceUnavailable)
		return
	}

	w.Write([]byte("OK"))
}

const (
	Routine_HttpApi string = "http-api"
	Routine_WsApi   string = "ws-api"
	Routine_Storage string = "storage"
)

func InitHealthz() {

	for _, item := range []string{
		Routine_HttpApi,
		Routine_WsApi,
		Routine_Storage,
	} {
		AddUnreadyRoutine(item)
	}
}

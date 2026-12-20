package main

import "net/http"

func getStatusAndFormat(state SystemdState, err error) (int, StateFormat) {
	var stateFormat StateFormat
	var status int

	switch {
	case err != nil:
		status = http.StatusServiceUnavailable
		stateFormat = StateFormat{State: err.Error(), Label: "Error getting state"}
	case state.IsRunning():
		status = http.StatusOK
		stateFormat = StateFormat{State: state.String(), Label: "Systemd state"}
	default:
		status = http.StatusInternalServerError
		stateFormat = StateFormat{State: state.String(), Label: "Systemd state"}
	}

	return status, stateFormat
}

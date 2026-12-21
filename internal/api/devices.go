package api

import (
	"errors"
	"net/http"
)

type DeviceEntry struct {
	Imei         string  `json:"imei"`
	Name         *string `json:"name"`
	FleetId      int64   `json:"fleet_id"`
	LastSeenAt   *string `json:"last_seen_at"`
	RunState     *string `json:"run_state"`
	StorageUsed  *uint64 `json:"storage_used"`
	StorageTotal *uint64 `json:"storage_total"`
	Signal       *string `json:"signal"`
}

func FetchDevices(invocation Invocation) ([]DeviceEntry, error) {
	request, err := AuthenticatedRequest(invocation, http.MethodGet, "/devices", nil)

	if err != nil {
		return nil, err
	}

	response, err := invocation.Client.Do(request)

	if err != nil {
		return nil, errors.New("the server could not be reached, check your internet access")
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, ServerError(response)
	}

	devices := []DeviceEntry{}

	err = Decode(response, &devices)

	if err != nil {
		return nil, err
	}

	return devices, nil
}

type NetworkIncident struct {
	Title     string `json:"title"`
	Effect    string `json:"effect"`
	StartedAt string `json:"started_at"`
}

func FetchNetworkIncidents(invocation Invocation) ([]NetworkIncident, error) {
	request, err := AuthenticatedRequest(invocation, http.MethodGet, "/network/incidents", nil)

	if err != nil {
		return nil, err
	}

	response, err := invocation.Client.Do(request)

	if err != nil {
		return nil, errors.New("the server could not be reached, check your internet access")
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, ServerError(response)
	}

	network := struct {
		Incidents []NetworkIncident `json:"incidents"`
	}{}

	err = Decode(response, &network)

	if err != nil {
		return nil, err
	}

	return network.Incidents, nil
}

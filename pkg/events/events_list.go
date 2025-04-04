package events

import (
	"github.com/Galdoba/edts/internal/definitions"
)

const (
	FILE_CREATED              = "file_created"
	FILE_MODIFIED             = "file_modified"
	FILE_REMOVED              = "file_removed"
	FILENAME_NORMALIZED       = "filename_normalized"
	SERVICE_STARTED           = "service_started"
	TRANSFERT_COMPLETE        = "transfert_complete"
	WORKSHEET_UPDATED         = "worksheet_updated"
	WORKSHEET_UPDATE_REQUSTED = "worksheet_update_requsted"
	PUBLISH_PATH_REQUSTED     = "edit_path_publish_requested"
)

func MapEventTypeToConsumers() map[string][]string {
	eventMap := make(map[string][]string)
	eventMap[FILE_CREATED] = []string{definitions.SERVICE_FILENAME_NORMALIZER}
	eventMap[WORKSHEET_UPDATE_REQUSTED] = []string{definitions.SERVICE_SPREADSHEET_TRACKER}
	eventMap[PUBLISH_PATH_REQUSTED] = []string{definitions.SERVICE_SPREADSHEET_TRACKER}

	return eventMap
}

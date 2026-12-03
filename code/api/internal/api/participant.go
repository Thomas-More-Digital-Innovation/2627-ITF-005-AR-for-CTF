package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

func listParticipantBooths(store Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		booths, err := store.ListBooths(r.Context())
		if err != nil {
			log.Printf("list booths: %v", err)
			WriteError(w, Internal)
			return
		}
		items := make([]ParticipantBooth, 0, len(booths))
		for _, booth := range booths {
			items = append(items, booth.Participant())
		}
		body, err := json.Marshal(items)
		if err != nil {
			log.Printf("encode booths: %v", err)
			WriteError(w, Internal)
			return
		}
		tag := ETag(body)
		w.Header().Set("ETag", tag)
		for _, candidate := range strings.Split(r.Header.Get("If-None-Match"), ",") {
			candidate = strings.TrimSpace(candidate)
			if candidate == tag || candidate == "*" {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
		writeJSONBody(w, http.StatusOK, body)
	}
}

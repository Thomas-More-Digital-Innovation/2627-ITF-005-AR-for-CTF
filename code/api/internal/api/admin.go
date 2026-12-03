package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"
)

func listAdminBooths(store Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		booths, err := store.ListBooths(r.Context())
		if err != nil {
			log.Printf("list admin booths: %v", err)
			WriteError(w, Internal)
			return
		}
		items := make([]AdminBooth, 0, len(booths))
		for _, booth := range booths {
			items = append(items, booth.Admin())
		}
		writeJSON(w, http.StatusOK, items)
	}
}

func createAdminBooth(store Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		in, ok := readBoothInput(w, r)
		if !ok {
			return
		}
		token, err := NewToken()
		if err != nil {
			log.Printf("generate booth token: %v", err)
			WriteError(w, Internal)
			return
		}
		booth, err := store.CreateBooth(r.Context(), token, in)
		if err != nil {
			log.Printf("create booth: %v", err)
			WriteError(w, Internal)
			return
		}
		writeJSON(w, http.StatusCreated, booth.Admin())
	}
}

func updateAdminBooth(store Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := boothID(w, r)
		if !ok {
			return
		}
		in, ok := readBoothInput(w, r)
		if !ok {
			return
		}
		booth, err := store.UpdateBooth(r.Context(), id, in)
		if writeStoreError(w, "update booth", err) {
			return
		}
		writeJSON(w, http.StatusOK, booth.Admin())
	}
}

func deleteAdminBooth(store Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := boothID(w, r)
		if !ok {
			return
		}
		if writeStoreError(w, "delete booth", store.DeleteBooth(r.Context(), id)) {
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func boothID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		WriteError(w, NotFound)
		return 0, false
	}
	return id, true
}

func readBoothInput(w http.ResponseWriter, r *http.Request) (BoothInput, bool) {
	var in BoothInput
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	if err := DecodeJSON(r.Body, &in); err != nil {
		WriteError(w, InvalidRequest)
		return BoothInput{}, false
	}
	if err := in.Validate(); err != nil {
		WriteError(w, InvalidRequest)
		return BoothInput{}, false
	}
	return in, true
}

func writeStoreError(w http.ResponseWriter, operation string, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrNotFound) {
		WriteError(w, NotFound)
		return true
	}
	log.Printf("%s: %v", operation, err)
	WriteError(w, Internal)
	return true
}

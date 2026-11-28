package main

import (
	"context"
	"log"
	"net/http"
	"slices"
	"sync"
	"time"
)

func newPetstoreServer() *Server {
	var mu sync.Mutex
	var seq int64
	store := map[int64]Pet{}

	return NewServer().
		Auth(func(ctx context.Context, creds AuthCredentials) (context.Context, error) {
			if creds.ApiKeyAuth != "pet-secret" {
				return nil, &APIError{ErrorCode: http.StatusUnauthorized, Description: "invalid api key"}
			}
			return ctx, nil
		}).
		AddPet(func(_ context.Context, req AddPetRequest) (AddPetResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			seq++
			pet := Pet{ID: seq, Name: req.Name, Tag: req.Tag}
			store[pet.ID] = pet
			return AddPetResponse{Pet: pet}, nil
		}).
		FindPets(func(_ context.Context, req FindPetsRequest) (FindPetsResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			var out []Pet
			for _, p := range store {
				if len(req.Tags) > 0 {
					if p.Tag == nil || !slices.Contains(req.Tags, *p.Tag) {
						continue
					}
				}
				out = append(out, p)
			}
			slices.SortFunc(out, func(a, b Pet) int { return int(a.ID - b.ID) })
			return FindPetsResponse{Result: out}, nil
		}).
		GetPetById(func(_ context.Context, req GetPetByIdRequest) (GetPetByIdResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			pet, ok := store[req.ID]
			if !ok {
				return GetPetByIdResponse{}, NewStatusError(http.StatusNotFound, ErrorModel{
					Code:    404,
					Message: "pet not found",
				})
			}
			return GetPetByIdResponse{Pet: pet}, nil
		})
}

func main() {
	_ = NewClient(&http.Client{
		Timeout:   10 * time.Second,
		Transport: ApiKeyAuthTransport{Base: http.DefaultTransport, Key: "pet-secret"},
	})
	log.Fatal(http.ListenAndServe(":8081", newPetstoreServer()))
}

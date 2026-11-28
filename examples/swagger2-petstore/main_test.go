package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestSwagger2UpgradeCSVQueryTyped404AndMock(t *testing.T) {
	ts := httptest.NewServer(newPetstoreServer())
	defer ts.Close()

	cli := NewClient(&http.Client{
		Transport: ApiKeyAuthTransport{Base: ts.Client().Transport, Key: "pet-secret"},
	})
	cli.BaseURL = ts.URL
	ctx := context.Background()

	catTag := "cat"
	dogTag := "dog"
	p1, err := cli.AddPet(ctx, AddPetRequest{Name: "Mochi", Tag: &catTag})
	if err != nil || p1.ID != 1 {
		t.Fatalf("AddPet 1 failed: %+v err=%v", p1, err)
	}
	if _, err := cli.AddPet(ctx, AddPetRequest{Name: "Rex", Tag: &dogTag}); err != nil {
		t.Fatalf("AddPet 2 failed: %v", err)
	}

	// CSV query slice (collectionFormat: csv -> ?tags=cat,bird)
	found, err := cli.FindPets(ctx, FindPetsRequest{Tags: []string{"cat", "bird"}})
	if err != nil || len(found.Result) != 1 || found.Result[0].Name != "Mochi" {
		t.Fatalf("FindPets CSV filter failed: %+v err=%v", found, err)
	}

	// Typed 404 ErrorModel extraction via errors.As (*StatusError[ErrorModel])
	_, err = cli.GetPetById(ctx, GetPetByIdRequest{ID: 999})
	var notFound *StatusError[ErrorModel]
	if !errors.As(err, &notFound) || notFound.StatusCode != http.StatusNotFound || notFound.Body.Code != 404 {
		t.Fatalf("expected typed *StatusError[ErrorModel](404), got %T (%v)", err, err)
	}

	// Verify gomock compatibility on generated API interface
	ctrl := gomock.NewController(t)
	mockAPI := NewMockAPI(ctrl)
	mockAPI.EXPECT().GetPetById(gomock.Any(), GetPetByIdRequest{ID: 1}).
		Return(GetPetByIdResponse{Pet: p1.Pet}, nil)
	got, err := mockAPI.GetPetById(ctx, GetPetByIdRequest{ID: 1})
	if err != nil || got.Name != "Mochi" {
		t.Fatalf("mock GetPetById failed: %+v err=%v", got, err)
	}
}

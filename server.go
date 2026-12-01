package main

// A basic demonistration of the WebFinger (RFC 7033) protocol

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
)

type Resource struct {
	Subject    string            `json:"subject"`
	Aliases    []string          `json:"aliases,omitempty"`
	Properties map[string]string `json:"properties,omitempty"`
	Links      []Link            `json:"links,omitempty"`
}

type Link struct {
	Relation           string            `json:"rel"`
	HypertextReference string            `json:"href"`
	Titles             map[string]string `json:"titles,omitempty"`
	Properties         map[string]string `json:"properties,omitempty"`
}

func getResource(w http.ResponseWriter, r *http.Request) {
	// get the query parameters
	// at minimum, there needs to be a resource parameter
	query := r.URL.Query()
	resourceParam := query.Get("resource")
	if resourceParam == "" {
		http.Error(w, "Must include 'resource' parameter", http.StatusBadRequest)
		return
	}
	relationParams := query["rel"]

	slog.Debug("Received Request", "method", r.Method, "remoteAddr", r.RemoteAddr, "resourceParam", resourceParam, "relationParams", relationParams)

	resource := doSearch(resourceParam, relationParams)

	w.Header().Set("Content-Type", "application/jrd+json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resource); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
		return
	}
}

func doSearch(resourceParam string, relationParams []string) Resource {
	// this is where a real datasource would be added

	// a dummy resource with some links
	link0 := Link{
		Relation:           "homepage",
		HypertextReference: "http://example.com",
	}
	link1 := Link{
		Relation:           "phone",
		HypertextReference: "tel:+12015550123",
		Properties:         map[string]string{"type": "home"},
	}

	resource := Resource{
		Subject: resourceParam,
		Links:   []Link{link0, link1},
	}

	if len(relationParams) > 0 {
		// look in the resource's links to see if they match the search
		var matched []Link
		for _, v := range resource.Links {
			for _, r := range relationParams {
				if v.Relation == r {
					matched = append(matched, v)
				}
			}
		}
		resource.Links = matched
	}

	return resource
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	slog.Info("Startup")

	http.HandleFunc("/.well-known/webfinger", getResource)
	http.ListenAndServe(":80", nil)
}

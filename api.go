package main

import (
	"encoding/json"
	"net/http"
	"net/url"
)

type ITunesResponse struct {
	Results []struct {
		TrackName string `json:"trackName"`

		ArtistName string `json:"artistName"`

		PrimaryGenreName string `json:"primaryGenreName"`

		ArtWorkURL string `json:"artworkUrl100"`
	} `json:"results"`
}

func cariMusik(query string) (string, string, string, string) {

	baseURL := "https://itunes.apple.com/search?term="
	finalURL := baseURL + url.QueryEscape(query) + "&limit=5"

	resp, err := http.Get(finalURL)

	if err != nil {
		return "", "", "", ""
	}

	defer resp.Body.Close()

	var data ITunesResponse

	json.NewDecoder(resp.Body).
		Decode(&data)

	if len(data.Results) == 0 {
		return "", "", "", ""
	}

	return data.Results[0].TrackName,
		data.Results[0].ArtistName,
		data.Results[0].PrimaryGenreName,
		data.Results[0].ArtWorkURL

}

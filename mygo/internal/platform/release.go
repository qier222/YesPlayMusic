package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Repo is where the app is made and released.
const Repo = "qier222/YesPlayMusic"

// LatestRelease asks GitHub for the latest release: its version without the
// v, and its page; found is false where there is none yet.
func LatestRelease(ctx context.Context, appVersion string) (version, page string, found bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+Repo+"/releases/latest", nil)
	if err != nil {
		return "", "", false, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "YesPlayMusic/"+appVersion)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", false, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return "", "", false, nil
	}
	if res.StatusCode != http.StatusOK {
		return "", "", false, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	var body struct {
		Tag  string `json:"tag_name"`
		Page string `json:"html_url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, res.Body, 1<<20)).Decode(&body); err != nil {
		return "", "", false, err
	}
	if body.Tag == "" {
		return "", "", false, nil
	}
	if body.Page == "" {
		body.Page = "https://github.com/" + Repo + "/releases"
	}
	return strings.TrimPrefix(body.Tag, "v"), body.Page, true, nil
}

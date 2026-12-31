package desktop

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	defaultUpdateAPIURL  = "https://api.github.com/repos/S0z1e/GitOwl/releases/latest"
	defaultReleaseWebURL = "https://github.com/S0z1e/GitOwl/releases/latest"
)

var releaseWebURL = defaultReleaseWebURL

type updateState struct {
	checking  bool
	checked   bool
	available bool
	latest    string
	url       string
	err       string
	// apiURL overrides defaultUpdateAPIURL in tests.
	apiURL string
}

type githubRelease struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
}

// compareVersions compares two dotted version strings (ignoring a leading "v").
// It returns 1 when latest > current, -1 when latest < current, and 0 when equal.
func compareVersions(current, latest string) int {
	a := parseVersionParts(current)
	b := parseVersionParts(latest)
	n := max(len(a), len(b))
	for i := range n {
		var x, y int
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if y > x {
			return 1
		}
		if y < x {
			return -1
		}
	}
	return 0
}

func parseVersionParts(v string) []int {
	v = strings.TrimSpace(strings.TrimPrefix(v, "v"))
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	if v == "" {
		return nil
	}
	fields := strings.Split(v, ".")
	parts := make([]int, 0, len(fields))
	for _, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			n = 0
		}
		parts = append(parts, n)
	}
	return parts
}

// CheckForUpdates checks GitHub Releases silently in the background.
// Network errors are ignored so offline launches stay quiet.
func (u *UI) CheckForUpdates() {
	u.startUpdateCheck(true)
}

func (u *UI) checkForUpdates() {
	u.startUpdateCheck(false)
}

func (u *UI) startUpdateCheck(silent bool) {
	if u.update.checking {
		return
	}
	u.update.checking = true
	if !silent {
		u.update.err = ""
	}
	endpoint := u.update.apiURL
	if endpoint == "" {
		endpoint = defaultUpdateAPIURL
	}
	current := u.opts.Version
	u.background(func() func() {
		rel, err := fetchLatestRelease(endpoint, current)
		return func() {
			u.update.checking = false
			if err != nil {
				if !silent {
					u.update.checked = true
					u.update.available = false
					u.update.err = err.Error()
				}
				return
			}
			u.update.checked = true
			u.update.err = ""
			u.update.latest = strings.TrimPrefix(rel.TagName, "v")
			u.update.url = rel.HTMLURL
			if u.update.url == "" {
				u.update.url = defaultReleaseWebURL
			}
			u.update.available = compareVersions(current, rel.TagName) > 0
		}
	})
}

func fetchLatestRelease(endpoint, version string) (githubRelease, error) {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return githubRelease{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	ua := "GitOwl"
	if version != "" {
		ua = "GitOwl/" + version
	}
	req.Header.Set("User-Agent", ua)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return githubRelease{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		if rel, fbErr := fetchLatestReleaseFromWebRedirect(releaseWebURL, ua); fbErr == nil {
			return rel, nil
		}
		return githubRelease{}, fmt.Errorf("HTTP %d (rate limit exceeded)", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return githubRelease{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return githubRelease{}, err
	}
	return rel, nil
}

// fetchLatestReleaseFromWebRedirect resolves the latest release tag by inspecting the
// redirect Location of the GitHub web releases/latest URL, avoiding REST API rate limits.
func fetchLatestReleaseFromWebRedirect(webURL, ua string) (githubRelease, error) {
	req, err := http.NewRequest(http.MethodHead, webURL, nil)
	if err != nil {
		return githubRelease{}, err
	}
	req.Header.Set("User-Agent", ua)

	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return githubRelease{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 300 || resp.StatusCode >= 400 {
		return githubRelease{}, fmt.Errorf("unexpected redirect status %d", resp.StatusCode)
	}
	loc := strings.TrimSpace(resp.Header.Get("Location"))
	if loc == "" {
		return githubRelease{}, fmt.Errorf("missing redirect location")
	}
	const marker = "/releases/tag/"
	idx := strings.LastIndex(loc, marker)
	if idx < 0 {
		return githubRelease{}, fmt.Errorf("unexpected redirect location %q", loc)
	}
	tag := loc[idx+len(marker):]
	if q := strings.IndexAny(tag, "?#/"); q >= 0 {
		tag = tag[:q]
	}
	if tag == "" {
		return githubRelease{}, fmt.Errorf("empty release tag")
	}
	return githubRelease{
		TagName: tag,
		HTMLURL: loc,
	}, nil
}

func (u *UI) aboutUpdateControls(c *ui.Context, tk kitTokens) {
	ui.Column(c).AlignItems(ui.Center).Gap(8).Padding(8, 0, 0, 0).Children(func() {
		label := u.t("updateCheck")
		if u.update.checking {
			label = u.t("updateChecking")
		}
		if kitSecondaryButton(c, label, tk, u.update.checking).Clicked() {
			u.checkForUpdates()
		}
		switch {
		case u.update.err != "":
			ui.Text(c, u.t("updateCheckFailed", "error", u.update.err)).
				FontSize(12).TextColor(tk.del).Wrap().TextAlign(ui.Center)
		case u.update.checked && u.update.available:
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, u.t("updateAvailable", "version", u.update.latest)).
					FontSize(12).TextColor(tk.accent)
				if kitPrimaryButton(c, u.t("updateOpenRelease"), tk, false).Clicked() {
					u.openURL(u.update.url)
				}
			})
		case u.update.checked:
			ui.Text(c, u.t("updateUpToDate")).FontSize(12).TextColor(tk.muted)
		}
	})
}

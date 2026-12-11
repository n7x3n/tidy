package selfmanage

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const url = "https://api.github.com/repos/n7x3n/tidy/releases/latest"
const CurrentVersion = "v0.2.0"

type GithubRelease struct {
	TagName string        `json:"tag_name"`
	Asset   []githubAsset `json:"assets"`
}
type githubAsset struct {
	Filename string `json:"name"`
	Url      string `json:"browser_download_url"`
}

func VersionCheck() (*GithubRelease, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "tidy")
	client := &http.Client{
		Timeout: 2 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%v", resp.Status)
	}
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var githubCall GithubRelease
	err = json.Unmarshal(bodyBytes, &githubCall)
	if err != nil {
		return nil, err
	}
	if githubCall.TagName == "" {
		return nil, fmt.Errorf("empty release tag received")
	}
	return &githubCall, nil
}
func Updater(githubData *GithubRelease) {
	if githubData == nil {
		return
	}
	exepath, err := os.Executable()
	if err != nil {
		fmt.Println("Error: couldn't locate executable")
		return
	}
	path, err := filepath.EvalSymlinks(exepath)
	if err != nil {
		fmt.Printf("Error: couldn't resolve symlink to executable %v\n", err)
		return
	}
	system := runtime.GOOS
	arch := runtime.GOARCH
	for _, asset := range githubData.Asset {
		if strings.Contains(asset.Filename, system) && strings.Contains(asset.Filename, arch) {
			req, err := http.NewRequest(http.MethodGet, asset.Url, nil)
			if err != nil {
				fmt.Printf("Error encountered: %v\n", err)
				return
			}
			req.Header.Set("User-Agent", "tidy")
			client := &http.Client{
				Timeout: 30 * time.Second,
			}
			fmt.Println("Downloading newer version")
			resp, err := client.Do(req)
			if err != nil {
				fmt.Println("Download failed. Please, try again later")
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				fmt.Println("Couldn't establish connection")
				return
			}
			exeName := fmt.Sprintf("%s.new", path)
			app, err := os.Create(exeName)
			if err != nil {
				fmt.Printf("Error: failed to create new app %v\n", err)
				return
			}
			_, err = io.Copy(app, resp.Body)
			if err != nil {
				fmt.Println("Download interrupted, please try again.")
				app.Close()
				os.Remove(exeName)
				return
			}
			if err := app.Close(); err != nil {
				fmt.Printf("Error: failed to close downloaded binary: %v\n", err)
				os.Remove(exeName)
				return
			}
			if system == "linux" || system == "darwin" {
				err := os.Chmod(exeName, 0755)
				if err != nil {
					fmt.Printf("Error: failed to give permissions to executable %v\n", err)
					os.Remove(exeName)
					return
				}
				err = os.Rename(exeName, path)
				if err != nil {
					fmt.Printf("Error, failed to rename executable %v\n", err)
					os.Remove(exeName)
					return
				}
				fmt.Println("Tidy has been successfully updated")
				return
			}
			if system == "windows" {
				oldExeName := fmt.Sprintf("%s.old", path)
				err := os.Rename(path, oldExeName)
				if err != nil {
					fmt.Printf("Error: couldn't remove old executable %v\n", err)
					os.Remove(exeName)
					return
				}
				err = os.Rename(exeName, path)
				if err != nil {
					fmt.Printf("Error: couldn't activate new executable %v\n", err)
					err := os.Rename(oldExeName, path)
					if err != nil {
						fmt.Printf("Error: couldn't roll back to path. Executable sits at: %s\n", oldExeName)
						return
					}
					os.Remove(exeName)
					return
				}
				fmt.Println("Tidy has been successfully updated")
				return
			}
		}
	}
	fmt.Println("Sorry, I couldn't find update for your system")
}

func WinOldPurger() {
	exepath, err := os.Executable()
	if err != nil {
		return
	}
	path, err := filepath.EvalSymlinks(exepath)
	if err != nil {
		return
	}
	oldExePath := fmt.Sprintf("%s.old", path)
	os.Remove(oldExePath)
}
func Showversion() {
	fmt.Printf("Tidy version: %s\n", CurrentVersion)
}
func UpdateCheck() bool {
	githubData, err := VersionCheck()
	if err != nil {
		fmt.Printf("Failed to check version from github: %v\n", err)
		return true
	}
	if githubData.TagName != CurrentVersion {
		Updater(githubData)
	} else {
		fmt.Println("Already up to date")
	}
	return true
}
func NewVersionChecker() {
	latestTag, err := VersionCheck()
	if err == nil {
		if latestTag.TagName != CurrentVersion {
			fmt.Printf("New version available: %s, you can download it here: https://github.com/n7x3n/tidy/releases/\nOr use '--update' flag\n", latestTag.TagName)
		}
	}
}

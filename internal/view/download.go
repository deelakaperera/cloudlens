package view

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/one2nc/cloudlens/internal/config"
	"github.com/one2nc/cloudlens/internal/ui/dialog"
	"github.com/rs/zerolog/log"
)

// withDownloadDir runs download with the saved download folder. When no folder
// is saved yet, or the config file cannot be read, it first asks for one,
// prefilled with defaultDir.
func withDownloadDir(app *App, defaultDir string, download func(dir string)) {
	dir, err := config.LoadDownloadDir(config.CloudlensConfigFile)
	if err != nil {
		log.Warn().Err(err).Msg("load download folder")
	}
	if dir != "" {
		download(dir)
		return
	}
	promptDownloadDir(app, defaultDir, download)
}

// promptDownloadDir shows the "Download to:" dialog. A confirmed, non-empty
// folder is saved to the config file and passed to download. If saving fails,
// the download still runs and a warning says the folder is not remembered.
func promptDownloadDir(app *App, initial string, download func(dir string)) {
	dialog.ShowInput(app.Content.Pages, "Download location", "Download to: ", initial, func(text string) bool {
		dir := strings.TrimSpace(text)
		if dir == "" {
			app.Flash().Warn("Enter a download folder, or press Esc to cancel")
			return false
		}
		saveErr := config.SaveDownloadDir(config.CloudlensConfigFile, dir)
		download(dir)
		if saveErr != nil {
			log.Error().Err(saveErr).Msg("save download folder")
			app.Flash().Warnf("Download folder %s was not remembered: %v", dir, saveErr)
		}
		return true
	})
}

// reportDownload flashes the outcome of a download and copies the saved path
// to the clipboard.
func reportDownload(app *App, path string, size int64, err error) {
	if err != nil {
		app.Flash().Err(err)
		return
	}
	name := filepath.Base(path)
	if cerr := clipboard.WriteAll(path); cerr != nil {
		log.Info().Msg(fmt.Sprintf("failed to copy %v to the clipboard: %v", path, cerr))
		app.Flash().Infof("%v with size %d bytes, downloaded to %v", name, size, path)
		return
	}
	app.Flash().Infof("%v with size %d bytes, downloaded and its path copied to the clipboard", name, size)
}

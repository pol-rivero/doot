package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"

	"github.com/pol-rivero/doot/lib/common/log"
	. "github.com/pol-rivero/doot/lib/types"
	"github.com/pol-rivero/doot/lib/utils"
)

func CloneRepoOrExit(repo string, dotfilesDir AbsolutePath) {
	if dirExists(dotfilesDir) {
		if dirExists(dotfilesDir.Join(".git")) {
			log.Warning("Bootstrap directory (%s) seems to have already been cloned. Skipping.", dotfilesDir)
		} else {
			log.Fatal("Bootstrap directory (%s) already exists, but it's not a git repository. Aborting.", dotfilesDir)
		}
		return
	}

	if err := createCloneDir(dotfilesDir); err != nil {
		log.Fatal("Failed to create bootstrap directory %s: %v", dotfilesDir, err)
	}

	repoDirName := filepath.Base(dotfilesDir.Str())
	gitUrl := getGitUrl(repo)
	log.Info("Cloning repository %s into %s (%s)", gitUrl, dotfilesDir, repoDirName)

	err := utils.RunCommand(dotfilesDir.Parent(), "git", "clone", "--recurse-submodules", "--", gitUrl, repoDirName)
	if err != nil {
		cleanupCloneDir(dotfilesDir)
		log.Fatal("Failed to clone repository: %v", err)
	}
}

func createCloneDir(dir AbsolutePath) error {
	err := os.Mkdir(dir.Str(), 0o777)
	if !os.IsPermission(err) || runtime.GOOS == "windows" || os.Geteuid() == 0 {
		return err
	}

	const script = `PATH=/usr/bin:/bin:/usr/sbin:/sbin
mkdir -m 700 "$1" && chown -h "$2" "$1"`
	owner := fmt.Sprintf("%d:%d", os.Geteuid(), os.Getegid())
	reason := fmt.Sprintf("Creating %s", dir)
	return utils.RunCommandAsRoot(dir.Parent(), reason, "/bin/sh", "-c", script, "doot", dir.Str(), owner)
}

func cleanupCloneDir(dotfilesDir AbsolutePath) {
	cleanupErr := os.Remove(dotfilesDir.Str())
	if cleanupErr != nil && !os.IsNotExist(cleanupErr) {
		log.Warning("Could not remove %s after failed clone: %v", dotfilesDir, cleanupErr)
	}
}

func dirExists(path AbsolutePath) bool {
	fileInfo, err := os.Stat(path.Str())
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
		log.Fatal("Error checking if directory %s exists: %v", path, err)
	}

	if !fileInfo.IsDir() {
		log.Fatal("Expected %s to be a directory, but it's not", path)
	}
	return true
}

func getGitUrl(repo string) string {
	if isShortGithubRepo(repo) {
		return "https://github.com/" + repo + ".git"
	}
	return repo
}

func isShortGithubRepo(repo string) bool {
	regex := regexp.MustCompile(`^[\w.-]+/[\w.-]+$`) // <user>/<repo>
	return regex.MatchString(repo)
}

package files

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aunefyren/wrapperr/models"
)

var link_path, _ = filepath.Abs("./config/links")

// linkMutex guards the link files, so a link being read (and marked expired)
// is never half-written, and housekeeping does not race a save.
var linkMutex sync.Mutex

// Build the on-disk path for a link file. Link file names are always either a
// user ID or a UUID, so anything able to express a directory traversal is
// rejected before it reaches the filesystem.
func buildLinkPath(fileName string) (string, error) {
	if fileName == "" ||
		strings.Contains(fileName, "/") ||
		strings.Contains(fileName, "\\") ||
		strings.Contains(fileName, "..") {
		log.Println("Rejected share link file name containing path separators.")
		return "", errors.New("Invalid share link.")
	}

	share_link_path := filepath.Join(link_path, fileName+".json")

	// Guard against the joined path landing outside the link directory. The
	// trailing separator matters: without it "./config/linksevil" would pass.
	if !strings.HasPrefix(share_link_path, link_path+string(os.PathSeparator)) {
		log.Println("Rejected share link file name resolving outside the link directory.")
		return "", errors.New("Invalid share link.")
	}

	return share_link_path, nil
}

// Save new link object to the correct path
func SaveLink(link_object *models.WrapperrShareLink, plexAuth bool) error {
	linkMutex.Lock()
	defer linkMutex.Unlock()

	// Check if the link folder exists
	err := CheckLinkDir()
	if err != nil {
		return err
	}

	file, err := json.MarshalIndent(link_object, "", "	")
	if err != nil {
		return err
	}

	var fileName string
	if plexAuth {
		fileName = strconv.Itoa(link_object.UserID)
	} else {
		fileName = link_object.Hash
	}

	link_object_path, err := buildLinkPath(fileName)
	if err != nil {
		return err
	}

	return writeFileAtomic(link_object_path, file)
}

// Create the directory in which links are stored
func CreateLinkDir() error {
	err := os.Mkdir(link_path, 0755)
	if err != nil {
		return err
	}

	return nil
}

// Check if the link directory exists. If not, attempt to create it
func CheckLinkDir() error {
	_, err := os.Stat(link_path)
	if os.IsNotExist(err) {
		log.Println("Link directory does not exist. Creating...")

		err := CreateLinkDir()
		if err != nil {
			return err
		}

		log.Println("Created link directory.")
	}

	return nil
}

func DeleteLink(fileName string) error {
	linkMutex.Lock()
	defer linkMutex.Unlock()

	linkpath, err := buildLinkPath(fileName)
	if err != nil {
		log.Println("Failed to create path. Error: " + err.Error())
		return errors.New("Failed to create path.")
	}
	err = os.Remove(linkpath)
	if err != nil {
		log.Println("Failed to delete file. Error: " + err.Error())
		return errors.New("Failed to delete file.")
	}
	return nil
}

// Read
func GetLink(fileName string) (*models.WrapperrShareLink, error) {
	linkMutex.Lock()
	defer linkMutex.Unlock()

	// Check if the link folder exists
	err := CheckLinkDir()
	if err != nil {
		return nil, err
	}

	link_object := models.WrapperrShareLink{}

	share_link_path, err := buildLinkPath(fileName)
	if err != nil {
		return nil, err
	}

	_, err = os.Stat(share_link_path)
	if err != nil {
		log.Println("Failed to load file from path. Returning error. Error: " + err.Error())
		return nil, errors.New("Invalid share link.")
	}

	file, err := os.ReadFile(share_link_path)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(file, &link_object)
	if err != nil {
		return nil, err
	}

	// Return config object
	return &link_object, nil
}

func CleanOldShareableLinks() {
	// Check if the link folder exists
	err := CheckLinkDir()
	if err != nil {
		log.Println("Failed to verify link directory exists. Error: " + err.Error())
		return
	}

	items, _ := os.ReadDir(link_path)

	for _, item := range items {
		if item.IsDir() {
			continue
		} else {
			if strings.HasSuffix(strings.ToLower(item.Name()), ".json") {
				fileNameParts := strings.Split(item.Name(), ".")
				if len(fileNameParts) != 2 {
					continue
				}
				linkObject, err := GetLink(fileNameParts[0])
				if err != nil {
					log.Println("Failed to load " + item.Name() + ". Error: " + err.Error())
					continue
				}
				now := time.Now()
				linkTime, err := time.Parse("2006-01-02", linkObject.Date)
				if err != nil {
					log.Println("Failed to parse " + item.Name() + " datetime. Error: " + err.Error())
					continue
				}
				linkTime = linkTime.Add(7 * 24 * time.Hour)
				if linkTime.Before(now) {
					log.Println("Deleting " + item.Name() + ".")
					err = DeleteLink(fileNameParts[0])
					if err != nil {
						log.Println("Failed to delete " + item.Name() + ". Error: " + err.Error())
					}
				}
			}
		}
	}
}

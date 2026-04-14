package config

import (
	"encoding/json"
	"os"

	"github.com/google/uuid"
)

const CONFIG_FILE_NAME = ".gatorconfig.json"

// Represents the JSON structure
type Config struct {
	DbURL           string    `json:"db_url"`
	CurrentUserName string    `json:"current_user_name"`
	CurrentUserID   uuid.UUID `json:"current_user_id"`
}

// Reads the .gatorconfig.json from the home directory
// Decodes the JSON string into the Config struct
// If a file doesnt exist, it creates a new one with default values and returns it
func Read() (Config, error) {
	config_path, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}

	// Read the file
	file_data, err := os.ReadFile(config_path)
	if err != nil {
		return Config{}, err
	}
	// print the file data for debugging
	//fmt.Printf("Read: %s", file_data)

	var config Config
	// Unmarshal the JSON data into the Config struct
	err = json.Unmarshal(file_data, &config)
	if err != nil {
		return Config{}, err
	}

	return config, nil
}

// Helper function to get the path to the .gatorconfig.json file in the user's home directory
func getConfigFilePath() (string, error) {
	home_dir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return home_dir + "/" + CONFIG_FILE_NAME, nil
}

// Sets the current user name and saves it to the .gatorconfig.json file
func (c *Config) SetUser(new_username string, id uuid.UUID) error {
	c.CurrentUserName = new_username
	c.CurrentUserID = id
	return c.save()
}

func (c *Config) ToString() string {
	return "{" + "DbURL: " + c.DbURL + ", CurrentUserName: " + c.CurrentUserName + "}"
}

// Saves the current Config struct to the .gatorconfig.json file in the user's home directory
func (c *Config) save() error {
	config_path, err := getConfigFilePath()
	if err != nil {
		return err
	}

	// Marshal the Config struct into JSON
	json_data, err := json.Marshal(c)
	if err != nil {
		return err
	}

	// Write the JSON data to the file
	err = os.WriteFile(config_path, json_data, 0o400)
	if err != nil {
		return err
	}
	return nil
}

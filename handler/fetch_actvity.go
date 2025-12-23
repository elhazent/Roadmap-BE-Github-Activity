package handler

import (
	"elhazent/github-activity/model"
	"encoding/json"
	"fmt"
	"net/http"
)

func FetchGitHubActivity(username string) error {
	response, err := http.Get(fmt.Sprintf("https://api.github.com/users/%s/events", username))
	if err != nil {
		return err
	}

	if response.StatusCode == 404 {
		return fmt.Errorf("User not found. please check the username")
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Error fetching data: %d", response.StatusCode)
	}

	var activities []model.ActivityModel
	if err := json.NewDecoder(response.Body).Decode(&activities); err != nil {
		return err
	}

	if len(activities) == 0 {
		return fmt.Errorf("no activity found")
	}

	for _, activity := range activities {
		var action string
		switch activity.Type {
		case "PushEvent":
			commitCount := len(activity.Payload.Commits)
			action = fmt.Sprintf("Pushed %d commit(s) to %s", commitCount, activity.Repo.Name)
		case "IssuesEvent":
			action = fmt.Sprintf("%s an issue in %s", activity.Payload.Action, activity.Repo.Name)
		case "WatchEvent":
			action = fmt.Sprintf("Starred %s", activity.Repo.Name)
		case "ForkEvent":
			action = fmt.Sprintf("Forked %s", activity.Repo.Name)
		case "CreateEvent":
			action = fmt.Sprintf("Created %s in %s", activity.Payload.RefType, activity.Repo.Name)
		default:
			action = fmt.Sprintf("%s in %s", activity.Type, activity.Repo.Name)
		}

		actionStyle := fmt.Sprintf("- %s", action)
		fmt.Println(actionStyle)
	}

	return nil
}

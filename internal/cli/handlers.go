package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dylst/gator/internal/database"
	"github.com/google/uuid"
)

func MiddlewareLoggedIn(handler func (s *State, cmd Command, user database.User) error) func (*State, Command) error {
	wrapper := func(s *State, cmd Command) error{
		currentUser, err := s.Db.GetUser(context.Background(), s.Config.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, currentUser)
	}

	return wrapper
}

func HandlerLogin(s *State, cmd Command) error {
	if len(cmd.Arguments) == 0 {
		return errors.New("username is required")
	}

	_, err := s.Db.GetUser(context.Background(), cmd.Arguments[0])
	if err != nil {
		return errors.New("user does not exist")
	}

	err = s.Config.SetUser(cmd.Arguments[0])
	if err != nil {
		return err
	}
	fmt.Println("User has been set.")
	return nil
}

func HandlerRegister(s *State, cmd Command) error {
	if len(cmd.Arguments) == 0 {
		return errors.New("username is required")
	}
	user_name := cmd.Arguments[0]
	_, err := s.Db.GetUser(context.Background(), user_name)
	if err == nil {
		return fmt.Errorf("user %s already exists", user_name)
	}
	current_time := time.Now()
	user_params := database.CreateUserParams{
		ID: uuid.New(),
		CreatedAt: current_time,
		UpdatedAt: current_time,
		Name: user_name,
	}
	user, err := s.Db.CreateUser(context.Background(), user_params)
	if err != nil {
		return err
	}
	s.Config.SetUser(user_name)
	fmt.Println("User was successfully created.", user)
	return nil
}

func HandlerReset(s *State, cmd Command) error {
	err := s.Db.DeleteUsers(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("Database reset successfully.")
	return nil
}

func HandlerGetUsers(s *State, cmd Command) error {
	users, err := s.Db.ListUsers(context.Background())
	if err != nil {
		return err
	}

	for _, user := range users {
		if user.Name == s.Config.CurrentUserName {
			fmt.Printf("* %v (current)\n", user.Name)
			continue
		}
		fmt.Printf("* %v\n", user.Name)
	}
	return nil
}

func HandlerFetchFeed(s *State, cmd Command) error {
	if len(cmd.Arguments) == 0 {
		return errors.New("time_between_reqs is required")
	}
	// url := "https://www.wagslane.dev/index.xml"

	// data, err := FetchFeed(context.Background(), url)
	// if err != nil {
	// 	return err
	// }
	// fmt.Println(data)

	timeBetweenReqs, err := time.ParseDuration(cmd.Arguments[0])
	if err != nil {
		return err
	}

	
	ticker := time.NewTicker(timeBetweenReqs)
	for ; ; <-ticker.C {
		// move func from main to here (rss.go) so we can call it
		fmt.Printf("Collecting feeds every %s\n", timeBetweenReqs)
		err := scrapeFeeds(s)
		if err != nil {
			return err
		}
	}
}

func HandlerAddFeed(s *State, cmd Command, user database.User) error {
	if len(cmd.Arguments) <= 1 {
		return errors.New("name and url are required")
	}
	name, url := cmd.Arguments[0], cmd.Arguments[1]
	current_time := time.Now()
	feed_id := uuid.New()

	feedParams := database.CreateFeedParams{
		ID: feed_id,
		CreatedAt: current_time,
		UpdatedAt: current_time,
		Name: name,
		Url: url,
		UserID: user.ID,
	}

	feedFollowParams := database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: current_time,
		UpdatedAt: current_time,
		UserID: user.ID,
		FeedID: feed_id,
	}

	feed, err := s.Db.CreateFeed(context.Background(), feedParams)
	if err != nil {
		return err
	}

	_, err = s.Db.CreateFeedFollow(context.Background(), feedFollowParams)
	if err != nil {
		return err
	}

	fmt.Println(feed)
	return nil
}

func HandlerListFeeds(s *State, cmd Command) error {
	data, err := s.Db.ListFeeds(context.Background())
	if err != nil {
		return err
	}
	fmt.Println(data)
	return nil
}

func HandlerFollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Arguments) < 1 {
		return errors.New("url is required")
	}

	feed, err := s.Db.GetFeed(context.Background(), cmd.Arguments[0])
	if err != nil {
		return err
	}
	
	current_time := time.Now()
	follow_params := database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: current_time,
		UpdatedAt: current_time,
		UserID: user.ID,
		FeedID: feed.ID,
	}

	data, err := s.Db.CreateFeedFollow(context.Background(), follow_params)
	if err != nil {
		return err
	}

	fmt.Println(data)
	return nil
}

func HandlerFollowing(s *State, cmd Command, user database.User) error {
	data, err := s.Db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	fmt.Println(data)
	return nil
}

func HandlerUnfollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Arguments) < 1 {
		return errors.New("url is required")
	}

	feed, err := s.Db.GetFeed(context.Background(), cmd.Arguments[0])
	if err != nil {
		return err
	}

	deleteFeedFollowParams := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	err = s.Db.DeleteFeedFollow(context.Background(), deleteFeedFollowParams)
	return err
}

func HandlerBrowse(s *State, cmd Command, user database.User) error {
	posts, err := s.Db.GetPostsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Println(post)
	}
	return nil
}
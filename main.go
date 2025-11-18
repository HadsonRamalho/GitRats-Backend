package main

import (
	"context"
	"fmt"

	"github.com/google/go-github/v79/github"
)

type User struct {
	ID                string
	GitHubId          int64  `json:"id"`
	Name              string `json:"name"`
	Email             string `json:"email"`
	Login             string `json:"login"`
	Url               string `json:"url"`
	AvatarUrl         string `json:"avatar_url"`
	Company           string `json:"company"`
	PublicRepos       int    `json:"public_repos"`
	TotalPrivateRepos int64  `json:"total_private_repos"`
	Collaborators     int    `json:"collaborators"`
}

func main() {
	client := github.NewClient(nil)

	var username string
	fmt.Println("Insira o nome de usuário: ")
	fmt.Scanf("%s", &username)

	user, _, err := client.Users.Get(context.Background(), username)
	if err != nil {
		println("Erro ao obter dados do usuário: ", err)
		return
	}

	gh := *user

	myUser := User{
		ID:                gh.GetNodeID(), // string
		GitHubId:          gh.GetID(),
		Name:              gh.GetName(),
		Email:             gh.GetEmail(),
		Login:             gh.GetLogin(),
		Url:               gh.GetHTMLURL(),
		AvatarUrl:         gh.GetAvatarURL(),
		Company:           gh.GetCompany(),
		PublicRepos:       gh.GetPublicRepos(),
		TotalPrivateRepos: gh.GetTotalPrivateRepos(),
		Collaborators:     gh.GetCollaborators(),
	}

	fmt.Printf("%+v\n", myUser)

}

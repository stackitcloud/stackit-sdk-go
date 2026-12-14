package main

import (
	"context"
	"fmt"
	"os"

	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
)

func main() {
	organizationId, ok := os.LookupEnv("STACKIT_ORGANIZATION_ID") // the uuid of your STACKIT organization
	if !ok {
		fmt.Fprintf(os.Stderr, "STACKIT_ORGANIZATION_ID env variable not set.\n")
		os.Exit(1)
	}

	// Create a new API client, that uses default authentication and configuration
	client, err := identity.NewAPIClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Creating API client: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()

	// Get the users for your organization
	listUsersResp, err := client.DefaultAPI.ListUsers(ctx, organizationId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ListUsers`: %v\n", err)
		os.Exit(1)
	} else {
		fmt.Printf("Number of users: %v\n", len(listUsersResp.Users))
	}

	// Create a group
	createGroupPayload := identity.CreateGroupPayload{
		DisplayName: "stackit_go_sdk_example_group",
	}
	createGroupResp, err := client.DefaultAPI.CreateGroup(ctx, organizationId).CreateGroupPayload(createGroupPayload).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CreateGroup`: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Created group with id %q.\n", *createGroupResp.Id)

	// Update a group
	updateGroupPayload := identity.UpdateGroupPayload{
		DisplayName: "updated_stackit_go_sdk_example_group",
		Description: utils.Ptr("Just some example group"),
	}
	_, err = client.DefaultAPI.UpdateGroup(ctx, organizationId, *createGroupResp.Id).UpdateGroupPayload(updateGroupPayload).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UpdateGroup`: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Updated group with id %q.\n", *createGroupResp.Id)

	// Get a group
	group, err := client.DefaultAPI.GetGroup(ctx, organizationId, *createGroupResp.Id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GetGroup`: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Group with id %q:\n", group.Id)
	fmt.Printf("* Created at: %q\n", group.CreatedAt)
	fmt.Printf("* Display name: %q\n", group.DisplayName)
	fmt.Printf("* Description: %q\n", group.Description)
	fmt.Printf("* Is top level: %t\n", group.IsTopLevel)
	fmt.Printf("* Origin: %q\n", group.Origin)

	// Delete a group
	err = client.DefaultAPI.DeleteGroup(ctx, organizationId, *createGroupResp.Id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling 'DeleteGroup': %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Deleting group with id %q.\n", *createGroupResp.Id)
}

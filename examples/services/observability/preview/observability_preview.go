package main

import (
	"context"
	"fmt"
	"os"

	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	observability "github.com/stackitcloud/stackit-sdk-go/services/observability/v2alphaapi"
	"github.com/stackitcloud/stackit-sdk-go/services/observability/v2alphaapi/wait"
)

func main() {
	region := "eu01"          // Region where the resources will be created
	projectId := "PROJECT_ID" // Your STACKIT project ID

	ctx := context.Background()

	// Create a new API client, that uses default authentication and configuration
	observabilityClient, err := observability.NewAPIClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Creating API client: %v\n", err)
		os.Exit(1)
	}

	// List the available plans
	listPlansResp, err := observabilityClient.DefaultAPI.ListPlans(ctx, projectId, region).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Error when listing plans: %v\n", err)
		os.Exit(1)
	}
	if len(listPlansResp.Plans) == 0 {
		fmt.Fprintf(os.Stderr, "[Observability] No plans available\n")
		os.Exit(1)
	}
	fmt.Println("Observability plans:")
	for i := range listPlansResp.Plans {
		plan := &listPlansResp.Plans[i]
		fmt.Printf("%s - %s\n", plan.PlanId, plan.Name)
	}
	fmt.Println()
	planId := listPlansResp.Plans[0].PlanId

	// Create an observability instance
	createInstancePayload := observability.CreateInstancePayload{
		Name:   "myExampleInstance",
		PlanId: planId,
	}
	createInstanceResp, err := observabilityClient.DefaultAPI.CreateInstance(ctx, projectId, region).CreateInstancePayload(createInstancePayload).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Error when creating instance: %v\n", err)
		os.Exit(1)
	}
	instanceId := createInstanceResp.InstanceId
	fmt.Printf("[Observability] Triggered creation of instance with ID: %s. Waiting for it to become ready...\n", instanceId)

	instance, err := wait.CreateInstanceWaitHandler(ctx, observabilityClient.DefaultAPI, instanceId, projectId, region).WaitWithContext(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Error when waiting for creation: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[Observability] Created instance with ID: %s and status: %s\n", instance.InstanceId, instance.Status)

	// Update the observability instance
	_, err = observabilityClient.DefaultAPI.PartialUpdateInstance(ctx, instanceId, projectId, region).PartialUpdateInstancePayload(observability.PartialUpdateInstancePayload{
		Name: utils.Ptr("myExampleInstanceUpdated"),
	}).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Error when updating instance: %v\n", err)
		os.Exit(1)
	}
	_, err = wait.PartialUpdateInstanceWaitHandler(ctx, observabilityClient.DefaultAPI, instanceId, projectId, region).WaitWithContext(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Error when waiting for update: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[Observability] Updated instance with ID: %s\n", instanceId)

	// List observability instances
	listInstancesResp, err := observabilityClient.DefaultAPI.ListInstances(ctx, projectId, region).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Error when listing instances: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[Observability] Number of instances: %v\n", len(listInstancesResp.Instances))

	// Create a scrape config
	jobName := "myExampleScrapeJob"
	createScrapeConfigPayload := observability.CreateScrapeConfigPayload{
		JobName:        jobName,
		MetricsPath:    utils.Ptr("/metrics"),
		Scheme:         utils.Ptr(observability.SCHEME_HTTPS),
		ScrapeInterval: "5m",
		ScrapeTimeout:  "2m",
		StaticConfigs: []observability.StaticConfigRequest{
			{
				Targets: []string{"example.com"},
			},
		},
	}
	_, err = observabilityClient.DefaultAPI.CreateScrapeConfig(ctx, instanceId, projectId, region).CreateScrapeConfigPayload(createScrapeConfigPayload).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Error when creating scrape config: %v\n", err)
		os.Exit(1)
	}
	_, err = wait.CreateScrapeConfigWaitHandler(ctx, observabilityClient.DefaultAPI, instanceId, jobName, projectId, region).WaitWithContext(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Error when waiting for scrape config creation: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[Observability] Created scrape config with job name: %s\n", jobName)

	// List scrape configs
	listScrapeConfigsResp, err := observabilityClient.DefaultAPI.ListScrapeConfigs(ctx, instanceId, projectId, region).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Error when listing scrape configs: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Scrape configs:")
	for i := range listScrapeConfigsResp.ScrapeConfigs {
		scrapeConfig := &listScrapeConfigsResp.ScrapeConfigs[i]
		fmt.Printf("%s - %s\n", scrapeConfig.JobName, scrapeConfig.ScrapeInterval)
	}
	fmt.Println()

	// Delete the scrape config
	_, err = observabilityClient.DefaultAPI.DeleteScrapeConfig(ctx, instanceId, jobName, projectId, region).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Error when deleting scrape config: %v\n", err)
		os.Exit(1)
	}
	_, err = wait.DeleteScrapeConfigWaitHandler(ctx, observabilityClient.DefaultAPI, instanceId, jobName, projectId, region).WaitWithContext(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Error when waiting for scrape config deletion: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[Observability] Deleted scrape config with job name: %s\n", jobName)

	// Delete the observability instance
	_, err = observabilityClient.DefaultAPI.DeleteInstance(ctx, instanceId, projectId, region).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Error when deleting instance: %v\n", err)
		os.Exit(1)
	}
	_, err = wait.DeleteInstanceWaitHandler(ctx, observabilityClient.DefaultAPI, instanceId, projectId, region).WaitWithContext(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Observability] Error when waiting for deletion: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[Observability] Deleted instance with ID: %s\n", instanceId)
}

package wait

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	"github.com/stackitcloud/stackit-sdk-go/core/wait"
	observability "github.com/stackitcloud/stackit-sdk-go/services/observability/v2alphaapi"
)

// CreateInstanceWaitHandler will wait for instance creation
func CreateInstanceWaitHandler(ctx context.Context, a observability.DefaultAPI, instanceId, projectId, regionId string) *wait.AsyncActionHandler[observability.InstanceResponse] {
	waitConfig := wait.WaiterHelper[observability.InstanceResponse, observability.Status]{
		FetchInstance: a.GetInstance(ctx, instanceId, projectId, regionId).Execute,
		GetState: func(s *observability.InstanceResponse) (observability.Status, error) {
			if s == nil {
				return "", errors.New("empty response")
			}
			if s.InstanceId != instanceId {
				return "", fmt.Errorf("instance id mismatch: expected %s, got %s", instanceId, s.InstanceId)
			}
			return s.Status, nil
		},
		ActiveState: []observability.Status{observability.STATUS_CREATE_SUCCEEDED},
		ErrorState:  []observability.Status{observability.STATUS_CREATE_FAILED},
	}

	handler := wait.New(waitConfig.Wait())
	handler.SetTimeout(45 * time.Minute)
	return handler
}

// PartialUpdateInstanceWaitHandler will wait for instance update
func PartialUpdateInstanceWaitHandler(ctx context.Context, a observability.DefaultAPI, instanceId, projectId, regionId string) *wait.AsyncActionHandler[observability.InstanceResponse] {
	waitConfig := wait.WaiterHelper[observability.InstanceResponse, observability.Status]{
		FetchInstance: a.GetInstance(ctx, instanceId, projectId, regionId).Execute,
		GetState: func(s *observability.InstanceResponse) (observability.Status, error) {
			if s == nil {
				return "", errors.New("empty response")
			}
			if s.InstanceId != instanceId {
				return "", fmt.Errorf("instance id mismatch: expected %s, got %s", instanceId, s.InstanceId)
			}
			return s.Status, nil
		},
		// The observability instance API may reply with create success in case the update was successful.
		ActiveState: []observability.Status{observability.STATUS_UPDATE_SUCCEEDED, observability.STATUS_CREATE_SUCCEEDED},
		ErrorState:  []observability.Status{observability.STATUS_UPDATE_FAILED, observability.STATUS_CREATE_FAILED},
	}

	handler := wait.New(waitConfig.Wait())
	handler.SetTimeout(30 * time.Minute)
	return handler
}

// DeleteInstanceWaitHandler will wait for instance deletion.
// The deletion is considered successful once the instance reports DELETE_SUCCEEDED or is not found anymore.
func DeleteInstanceWaitHandler(ctx context.Context, a observability.DefaultAPI, instanceId, projectId, regionId string) *wait.AsyncActionHandler[observability.InstanceResponse] {
	handler := wait.New(func() (waitFinished bool, response *observability.InstanceResponse, err error) {
		s, err := a.GetInstance(ctx, instanceId, projectId, regionId).Execute()
		if err != nil {
			var oapiErr *oapierror.GenericOpenAPIError
			if errors.As(err, &oapiErr) && (oapiErr.StatusCode == http.StatusNotFound || oapiErr.StatusCode == http.StatusGone) {
				return true, nil, nil
			}
			return false, nil, err
		}
		if s == nil {
			return false, nil, errors.New("empty response")
		}
		if s.InstanceId != instanceId {
			return false, nil, fmt.Errorf("instance id mismatch: expected %s, got %s", instanceId, s.InstanceId)
		}
		switch s.Status {
		case observability.STATUS_DELETE_SUCCEEDED:
			return true, s, nil
		case observability.STATUS_DELETE_FAILED:
			return true, s, fmt.Errorf("waiting failed. state is %v", s.Status)
		}
		return false, nil, nil
	})
	handler.SetTimeout(20 * time.Minute)
	return handler
}

// CreateScrapeConfigWaitHandler will wait for scrape config creation
func CreateScrapeConfigWaitHandler(ctx context.Context, a observability.DefaultAPI, instanceId, jobName, projectId, regionId string) *wait.AsyncActionHandler[observability.ListScrapeConfigsResponse] {
	handler := wait.New(func() (waitFinished bool, response *observability.ListScrapeConfigsResponse, err error) {
		s, err := a.ListScrapeConfigs(ctx, instanceId, projectId, regionId).Execute()
		if err != nil {
			return false, nil, err
		}
		if s == nil {
			return false, nil, errors.New("empty response")
		}
		for i := range s.ScrapeConfigs {
			if s.ScrapeConfigs[i].JobName == jobName {
				return true, s, nil
			}
		}
		return false, nil, nil
	})
	handler.SetTimeout(5 * time.Minute)
	return handler
}

// DeleteScrapeConfigWaitHandler will wait for scrape config deletion
func DeleteScrapeConfigWaitHandler(ctx context.Context, a observability.DefaultAPI, instanceId, jobName, projectId, regionId string) *wait.AsyncActionHandler[observability.ListScrapeConfigsResponse] {
	handler := wait.New(func() (waitFinished bool, response *observability.ListScrapeConfigsResponse, err error) {
		s, err := a.ListScrapeConfigs(ctx, instanceId, projectId, regionId).Execute()
		if err != nil {
			return false, nil, err
		}
		if s == nil {
			return false, nil, errors.New("empty response")
		}
		for i := range s.ScrapeConfigs {
			if s.ScrapeConfigs[i].JobName == jobName {
				return false, nil, nil
			}
		}
		return true, s, nil
	})
	handler.SetTimeout(3 * time.Minute)
	return handler
}

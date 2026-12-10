package wait

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	observability "github.com/stackitcloud/stackit-sdk-go/services/observability/v2alphaapi"
)

type mockSettings struct {
	getFails       bool
	getStatusCode  int
	resourceState  observability.Status
	instanceId     string
	scrapeConfigs  []observability.ScrapeConfigResponse
	getReturnsNil  bool
	listReturnsNil bool
}

func newAPIMock(settings *mockSettings) observability.DefaultAPI {
	return &observability.DefaultAPIServiceMock{
		GetInstanceExecuteMock: utils.Ptr(func(_ observability.ApiGetInstanceRequest) (*observability.InstanceResponse, error) {
			if settings.getFails {
				statusCode := settings.getStatusCode
				if statusCode == 0 {
					statusCode = 500
				}
				return nil, &oapierror.GenericOpenAPIError{
					StatusCode: statusCode,
				}
			}
			if settings.getReturnsNil {
				return nil, nil
			}

			instanceId := settings.instanceId
			if instanceId == "" {
				instanceId = "iid"
			}
			return &observability.InstanceResponse{
				InstanceId: instanceId,
				Status:     settings.resourceState,
			}, nil
		}),
		ListScrapeConfigsExecuteMock: utils.Ptr(func(_ observability.ApiListScrapeConfigsRequest) (*observability.ListScrapeConfigsResponse, error) {
			if settings.getFails {
				statusCode := settings.getStatusCode
				if statusCode == 0 {
					statusCode = 500
				}
				return nil, &oapierror.GenericOpenAPIError{
					StatusCode: statusCode,
				}
			}
			if settings.listReturnsNil {
				return nil, nil
			}

			return &observability.ListScrapeConfigsResponse{
				ScrapeConfigs: settings.scrapeConfigs,
			}, nil
		}),
	}
}

func TestCreateInstanceWaitHandler(t *testing.T) {
	tests := []struct {
		desc          string
		getFails      bool
		getReturnsNil bool
		resourceState observability.Status
		instanceId    string
		wantErr       bool
		wantResp      bool
	}{
		{
			desc:          "create_succeeded",
			resourceState: observability.STATUS_CREATE_SUCCEEDED,
			wantErr:       false,
			wantResp:      true,
		},
		{
			desc:          "create_failed",
			resourceState: observability.STATUS_CREATE_FAILED,
			wantErr:       true,
			wantResp:      true,
		},
		{
			desc:     "get_fails",
			getFails: true,
			wantErr:  true,
			wantResp: false,
		},
		{
			desc:          "instance_id_mismatch",
			resourceState: observability.STATUS_CREATE_SUCCEEDED,
			instanceId:    "other-iid",
			wantErr:       true,
			wantResp:      false,
		},
		{
			desc:          "empty_response",
			getReturnsNil: true,
			wantErr:       true,
			wantResp:      false,
		},
		{
			desc:          "timeout",
			resourceState: observability.STATUS_CREATING,
			wantErr:       true,
			wantResp:      false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				apiClient := newAPIMock(&mockSettings{
					getFails:      tt.getFails,
					getReturnsNil: tt.getReturnsNil,
					resourceState: tt.resourceState,
					instanceId:    tt.instanceId,
				})

				var wantRes *observability.InstanceResponse
				if tt.wantResp {
					wantRes = &observability.InstanceResponse{
						InstanceId: "iid",
						Status:     tt.resourceState,
					}
				}

				handler := CreateInstanceWaitHandler(context.Background(), apiClient, "iid", "pid", "eu01")

				gotRes, err := handler.SetTimeout(10 * time.Millisecond).WaitWithContext(context.Background())

				if (err != nil) != tt.wantErr {
					t.Fatalf("handler error = %v, wantErr %v", err, tt.wantErr)
				}
				if !cmp.Equal(gotRes, wantRes) {
					t.Fatalf("handler gotRes = %v, want %v", gotRes, wantRes)
				}
			})
		})
	}
}

func TestPartialUpdateInstanceWaitHandler(t *testing.T) {
	tests := []struct {
		desc          string
		getFails      bool
		getReturnsNil bool
		resourceState observability.Status
		instanceId    string
		wantErr       bool
		wantResp      bool
	}{
		{
			desc:          "update_succeeded",
			resourceState: observability.STATUS_UPDATE_SUCCEEDED,
			wantErr:       false,
			wantResp:      true,
		},
		{
			desc:          "update_succeeded_with_create_succeeded_state",
			resourceState: observability.STATUS_CREATE_SUCCEEDED,
			wantErr:       false,
			wantResp:      true,
		},
		{
			desc:          "update_failed",
			resourceState: observability.STATUS_UPDATE_FAILED,
			wantErr:       true,
			wantResp:      true,
		},
		{
			desc:     "get_fails",
			getFails: true,
			wantErr:  true,
			wantResp: false,
		},
		{
			desc:          "instance_id_mismatch",
			resourceState: observability.STATUS_UPDATE_SUCCEEDED,
			instanceId:    "other-iid",
			wantErr:       true,
			wantResp:      false,
		},
		{
			desc:          "empty_response",
			getReturnsNil: true,
			wantErr:       true,
			wantResp:      false,
		},
		{
			desc:          "timeout",
			resourceState: observability.STATUS_UPDATING,
			wantErr:       true,
			wantResp:      false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				apiClient := newAPIMock(&mockSettings{
					getFails:      tt.getFails,
					getReturnsNil: tt.getReturnsNil,
					resourceState: tt.resourceState,
					instanceId:    tt.instanceId,
				})

				var wantRes *observability.InstanceResponse
				if tt.wantResp {
					wantRes = &observability.InstanceResponse{
						InstanceId: "iid",
						Status:     tt.resourceState,
					}
				}

				handler := PartialUpdateInstanceWaitHandler(context.Background(), apiClient, "iid", "pid", "eu01")

				gotRes, err := handler.SetTimeout(10 * time.Millisecond).WaitWithContext(context.Background())

				if (err != nil) != tt.wantErr {
					t.Fatalf("handler error = %v, wantErr %v", err, tt.wantErr)
				}
				if !cmp.Equal(gotRes, wantRes) {
					t.Fatalf("handler gotRes = %v, want %v", gotRes, wantRes)
				}
			})
		})
	}
}

func TestDeleteInstanceWaitHandler(t *testing.T) {
	tests := []struct {
		desc          string
		getFails      bool
		getStatusCode int
		getReturnsNil bool
		resourceState observability.Status
		instanceId    string
		wantErr       bool
		wantResp      bool
	}{
		{
			desc:          "delete_succeeded",
			resourceState: observability.STATUS_DELETE_SUCCEEDED,
			wantErr:       false,
			wantResp:      true,
		},
		{
			desc:          "instance_not_found",
			getFails:      true,
			getStatusCode: 404,
			wantErr:       false,
			wantResp:      false,
		},
		{
			desc:          "instance_gone",
			getFails:      true,
			getStatusCode: 410,
			wantErr:       false,
			wantResp:      false,
		},
		{
			desc:          "delete_failed",
			resourceState: observability.STATUS_DELETE_FAILED,
			wantErr:       true,
			wantResp:      true,
		},
		{
			desc:     "get_fails",
			getFails: true,
			wantErr:  true,
			wantResp: false,
		},
		{
			desc:          "instance_id_mismatch",
			resourceState: observability.STATUS_DELETE_SUCCEEDED,
			instanceId:    "other-iid",
			wantErr:       true,
			wantResp:      false,
		},
		{
			desc:          "empty_response",
			getReturnsNil: true,
			wantErr:       true,
			wantResp:      false,
		},
		{
			desc:          "timeout",
			resourceState: observability.STATUS_DELETING,
			wantErr:       true,
			wantResp:      false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				apiClient := newAPIMock(&mockSettings{
					getFails:      tt.getFails,
					getStatusCode: tt.getStatusCode,
					getReturnsNil: tt.getReturnsNil,
					resourceState: tt.resourceState,
					instanceId:    tt.instanceId,
				})

				var wantRes *observability.InstanceResponse
				if tt.wantResp {
					wantRes = &observability.InstanceResponse{
						InstanceId: "iid",
						Status:     tt.resourceState,
					}
				}

				handler := DeleteInstanceWaitHandler(context.Background(), apiClient, "iid", "pid", "eu01")

				gotRes, err := handler.SetTimeout(10 * time.Millisecond).WaitWithContext(context.Background())

				if (err != nil) != tt.wantErr {
					t.Fatalf("handler error = %v, wantErr %v", err, tt.wantErr)
				}
				if !cmp.Equal(gotRes, wantRes) {
					t.Fatalf("handler gotRes = %v, want %v", gotRes, wantRes)
				}
			})
		})
	}
}

func TestCreateScrapeConfigWaitHandler(t *testing.T) {
	tests := []struct {
		desc           string
		getFails       bool
		listReturnsNil bool
		scrapeConfigs  []observability.ScrapeConfigResponse
		wantErr        bool
		wantResp       bool
	}{
		{
			desc: "create_succeeded",
			scrapeConfigs: []observability.ScrapeConfigResponse{
				{JobName: "job"},
				{JobName: "other-job"},
			},
			wantErr:  false,
			wantResp: true,
		},
		{
			desc: "timeout",
			scrapeConfigs: []observability.ScrapeConfigResponse{
				{JobName: "other-job"},
			},
			wantErr:  true,
			wantResp: false,
		},
		{
			desc:          "get_fails",
			getFails:      true,
			scrapeConfigs: []observability.ScrapeConfigResponse{},
			wantErr:       true,
			wantResp:      false,
		},
		{
			desc:           "empty_response",
			listReturnsNil: true,
			wantErr:        true,
			wantResp:       false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				apiClient := newAPIMock(&mockSettings{
					getFails:       tt.getFails,
					listReturnsNil: tt.listReturnsNil,
					scrapeConfigs:  tt.scrapeConfigs,
				})

				var wantRes *observability.ListScrapeConfigsResponse
				if tt.wantResp {
					wantRes = &observability.ListScrapeConfigsResponse{
						ScrapeConfigs: tt.scrapeConfigs,
					}
				}

				handler := CreateScrapeConfigWaitHandler(context.Background(), apiClient, "", "job", "", "")

				gotRes, err := handler.SetTimeout(10 * time.Millisecond).WaitWithContext(context.Background())

				if (err != nil) != tt.wantErr {
					t.Fatalf("handler error = %v, wantErr %v", err, tt.wantErr)
				}
				if !cmp.Equal(gotRes, wantRes) {
					t.Fatalf("handler gotRes = %v, want %v", gotRes, wantRes)
				}
			})
		})
	}
}

func TestDeleteScrapeConfigWaitHandler(t *testing.T) {
	tests := []struct {
		desc           string
		getFails       bool
		listReturnsNil bool
		scrapeConfigs  []observability.ScrapeConfigResponse
		wantErr        bool
		wantResp       bool
	}{
		{
			desc: "delete_succeeded",
			scrapeConfigs: []observability.ScrapeConfigResponse{
				{JobName: "other-job"},
			},
			wantErr:  false,
			wantResp: true,
		},
		{
			desc: "timeout",
			scrapeConfigs: []observability.ScrapeConfigResponse{
				{JobName: "job"},
			},
			wantErr:  true,
			wantResp: false,
		},
		{
			desc:          "get_fails",
			getFails:      true,
			scrapeConfigs: []observability.ScrapeConfigResponse{},
			wantErr:       true,
			wantResp:      false,
		},
		{
			desc:           "empty_response",
			listReturnsNil: true,
			wantErr:        true,
			wantResp:       false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				apiClient := newAPIMock(&mockSettings{
					getFails:       tt.getFails,
					listReturnsNil: tt.listReturnsNil,
					scrapeConfigs:  tt.scrapeConfigs,
				})

				var wantRes *observability.ListScrapeConfigsResponse
				if tt.wantResp {
					wantRes = &observability.ListScrapeConfigsResponse{
						ScrapeConfigs: tt.scrapeConfigs,
					}
				}

				handler := DeleteScrapeConfigWaitHandler(context.Background(), apiClient, "", "job", "", "")

				gotRes, err := handler.SetTimeout(10 * time.Millisecond).WaitWithContext(context.Background())

				if (err != nil) != tt.wantErr {
					t.Fatalf("handler error = %v, wantErr %v", err, tt.wantErr)
				}
				if !cmp.Equal(gotRes, wantRes) {
					t.Fatalf("handler gotRes = %v, want %v", gotRes, wantRes)
				}
			})
		})
	}
}

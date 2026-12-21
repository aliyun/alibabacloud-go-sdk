// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEntityPortraitStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDimensions(v []*GetEntityPortraitStatusResponseBodyDimensions) *GetEntityPortraitStatusResponseBody
	GetDimensions() []*GetEntityPortraitStatusResponseBodyDimensions
	SetFailedOperations(v int32) *GetEntityPortraitStatusResponseBody
	GetFailedOperations() *int32
	SetHasRefreshAlert(v bool) *GetEntityPortraitStatusResponseBody
	GetHasRefreshAlert() *bool
	SetInitialized(v bool) *GetEntityPortraitStatusResponseBody
	GetInitialized() *bool
	SetPausedMentalModels(v int32) *GetEntityPortraitStatusResponseBody
	GetPausedMentalModels() *int32
	SetPendingConsolidation(v int32) *GetEntityPortraitStatusResponseBody
	GetPendingConsolidation() *int32
	SetPendingOperations(v int32) *GetEntityPortraitStatusResponseBody
	GetPendingOperations() *int32
	SetTotalDocuments(v int32) *GetEntityPortraitStatusResponseBody
	GetTotalDocuments() *int32
	SetTotalNodes(v int32) *GetEntityPortraitStatusResponseBody
	GetTotalNodes() *int32
	SetWorkspace(v string) *GetEntityPortraitStatusResponseBody
	GetWorkspace() *string
}

type GetEntityPortraitStatusResponseBody struct {
	// The refresh status of each cognitive dimension.
	//
	// example:
	//
	// [{"dimension":"infrastructure","isStale":false,"lastRefreshedAt":"2026-12-01T06:00:00Z","lastRefreshFailedAt":null}]
	Dimensions []*GetEntityPortraitStatusResponseBodyDimensions `json:"dimensions,omitempty" xml:"dimensions,omitempty" type:"Repeated"`
	// The number of failed operations.
	//
	// example:
	//
	// 0
	FailedOperations *int32 `json:"failedOperations,omitempty" xml:"failedOperations,omitempty"`
	// Specifies whether a refresh failure alert exists.
	//
	// example:
	//
	// false
	HasRefreshAlert *bool `json:"hasRefreshAlert,omitempty" xml:"hasRefreshAlert,omitempty"`
	// Specifies whether the portrait template is ready.
	//
	// example:
	//
	// true
	Initialized *bool `json:"initialized,omitempty" xml:"initialized,omitempty"`
	// The number of portraits with paused refresh.
	//
	// example:
	//
	// 0
	PausedMentalModels *int32 `json:"pausedMentalModels,omitempty" xml:"pausedMentalModels,omitempty"`
	// The number of updates pending consolidation.
	//
	// example:
	//
	// 0
	PendingConsolidation *int32 `json:"pendingConsolidation,omitempty" xml:"pendingConsolidation,omitempty"`
	// The number of pending operations.
	//
	// example:
	//
	// 0
	PendingOperations *int32 `json:"pendingOperations,omitempty" xml:"pendingOperations,omitempty"`
	// The number of documents.
	//
	// example:
	//
	// 3
	TotalDocuments *int32 `json:"totalDocuments,omitempty" xml:"totalDocuments,omitempty"`
	// The number of fact nodes.
	//
	// example:
	//
	// 12
	TotalNodes *int32 `json:"totalNodes,omitempty" xml:"totalNodes,omitempty"`
	// The workspace.
	//
	// example:
	//
	// prod-cn-beijing
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetEntityPortraitStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitStatusResponseBody) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitStatusResponseBody) GetDimensions() []*GetEntityPortraitStatusResponseBodyDimensions {
	return s.Dimensions
}

func (s *GetEntityPortraitStatusResponseBody) GetFailedOperations() *int32 {
	return s.FailedOperations
}

func (s *GetEntityPortraitStatusResponseBody) GetHasRefreshAlert() *bool {
	return s.HasRefreshAlert
}

func (s *GetEntityPortraitStatusResponseBody) GetInitialized() *bool {
	return s.Initialized
}

func (s *GetEntityPortraitStatusResponseBody) GetPausedMentalModels() *int32 {
	return s.PausedMentalModels
}

func (s *GetEntityPortraitStatusResponseBody) GetPendingConsolidation() *int32 {
	return s.PendingConsolidation
}

func (s *GetEntityPortraitStatusResponseBody) GetPendingOperations() *int32 {
	return s.PendingOperations
}

func (s *GetEntityPortraitStatusResponseBody) GetTotalDocuments() *int32 {
	return s.TotalDocuments
}

func (s *GetEntityPortraitStatusResponseBody) GetTotalNodes() *int32 {
	return s.TotalNodes
}

func (s *GetEntityPortraitStatusResponseBody) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetEntityPortraitStatusResponseBody) SetDimensions(v []*GetEntityPortraitStatusResponseBodyDimensions) *GetEntityPortraitStatusResponseBody {
	s.Dimensions = v
	return s
}

func (s *GetEntityPortraitStatusResponseBody) SetFailedOperations(v int32) *GetEntityPortraitStatusResponseBody {
	s.FailedOperations = &v
	return s
}

func (s *GetEntityPortraitStatusResponseBody) SetHasRefreshAlert(v bool) *GetEntityPortraitStatusResponseBody {
	s.HasRefreshAlert = &v
	return s
}

func (s *GetEntityPortraitStatusResponseBody) SetInitialized(v bool) *GetEntityPortraitStatusResponseBody {
	s.Initialized = &v
	return s
}

func (s *GetEntityPortraitStatusResponseBody) SetPausedMentalModels(v int32) *GetEntityPortraitStatusResponseBody {
	s.PausedMentalModels = &v
	return s
}

func (s *GetEntityPortraitStatusResponseBody) SetPendingConsolidation(v int32) *GetEntityPortraitStatusResponseBody {
	s.PendingConsolidation = &v
	return s
}

func (s *GetEntityPortraitStatusResponseBody) SetPendingOperations(v int32) *GetEntityPortraitStatusResponseBody {
	s.PendingOperations = &v
	return s
}

func (s *GetEntityPortraitStatusResponseBody) SetTotalDocuments(v int32) *GetEntityPortraitStatusResponseBody {
	s.TotalDocuments = &v
	return s
}

func (s *GetEntityPortraitStatusResponseBody) SetTotalNodes(v int32) *GetEntityPortraitStatusResponseBody {
	s.TotalNodes = &v
	return s
}

func (s *GetEntityPortraitStatusResponseBody) SetWorkspace(v string) *GetEntityPortraitStatusResponseBody {
	s.Workspace = &v
	return s
}

func (s *GetEntityPortraitStatusResponseBody) Validate() error {
	if s.Dimensions != nil {
		for _, item := range s.Dimensions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetEntityPortraitStatusResponseBodyDimensions struct {
	// The dimension identifier.
	//
	// example:
	//
	// infrastructure
	Dimension *string `json:"dimension,omitempty" xml:"dimension,omitempty"`
	// Specifies whether the portrait is stale.
	//
	// example:
	//
	// false
	IsStale *bool `json:"isStale,omitempty" xml:"isStale,omitempty"`
	// The time of the last refresh failure. The value is null if there are no failure records.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2026-12-01T06:00:00Z
	LastRefreshFailedAt *string `json:"lastRefreshFailedAt,omitempty" xml:"lastRefreshFailedAt,omitempty"`
	// The time of the last refresh. The value is null if the portrait has not been refreshed.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2026-12-01T06:00:00Z
	LastRefreshedAt *string `json:"lastRefreshedAt,omitempty" xml:"lastRefreshedAt,omitempty"`
}

func (s GetEntityPortraitStatusResponseBodyDimensions) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitStatusResponseBodyDimensions) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitStatusResponseBodyDimensions) GetDimension() *string {
	return s.Dimension
}

func (s *GetEntityPortraitStatusResponseBodyDimensions) GetIsStale() *bool {
	return s.IsStale
}

func (s *GetEntityPortraitStatusResponseBodyDimensions) GetLastRefreshFailedAt() *string {
	return s.LastRefreshFailedAt
}

func (s *GetEntityPortraitStatusResponseBodyDimensions) GetLastRefreshedAt() *string {
	return s.LastRefreshedAt
}

func (s *GetEntityPortraitStatusResponseBodyDimensions) SetDimension(v string) *GetEntityPortraitStatusResponseBodyDimensions {
	s.Dimension = &v
	return s
}

func (s *GetEntityPortraitStatusResponseBodyDimensions) SetIsStale(v bool) *GetEntityPortraitStatusResponseBodyDimensions {
	s.IsStale = &v
	return s
}

func (s *GetEntityPortraitStatusResponseBodyDimensions) SetLastRefreshFailedAt(v string) *GetEntityPortraitStatusResponseBodyDimensions {
	s.LastRefreshFailedAt = &v
	return s
}

func (s *GetEntityPortraitStatusResponseBodyDimensions) SetLastRefreshedAt(v string) *GetEntityPortraitStatusResponseBodyDimensions {
	s.LastRefreshedAt = &v
	return s
}

func (s *GetEntityPortraitStatusResponseBodyDimensions) Validate() error {
	return dara.Validate(s)
}

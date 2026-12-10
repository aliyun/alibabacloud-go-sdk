// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMaterializedViewsUtilityByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSinceCreated(v bool) *GetMaterializedViewsUtilityByProjectRequest
	GetSinceCreated() *bool
}

type GetMaterializedViewsUtilityByProjectRequest struct {
	// Specifies whether to accumulate statistics. A value of true indicates that the statistics are accumulated since creation. A value of false indicates that the statistics are calculated for a single day. Default value: true.
	SinceCreated *bool `json:"sinceCreated,omitempty" xml:"sinceCreated,omitempty"`
}

func (s GetMaterializedViewsUtilityByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMaterializedViewsUtilityByProjectRequest) GoString() string {
	return s.String()
}

func (s *GetMaterializedViewsUtilityByProjectRequest) GetSinceCreated() *bool {
	return s.SinceCreated
}

func (s *GetMaterializedViewsUtilityByProjectRequest) SetSinceCreated(v bool) *GetMaterializedViewsUtilityByProjectRequest {
	s.SinceCreated = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectRequest) Validate() error {
	return dara.Validate(s)
}

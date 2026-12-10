// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMaterializedViewsUtilityRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSinceCreated(v bool) *GetMaterializedViewsUtilityRequest
	GetSinceCreated() *bool
}

type GetMaterializedViewsUtilityRequest struct {
	// The statistical scope. A value of true indicates the cumulative benefits up to the latest statistics date. A value of false indicates the benefits of the previous day. Default value: true.
	SinceCreated *bool `json:"sinceCreated,omitempty" xml:"sinceCreated,omitempty"`
}

func (s GetMaterializedViewsUtilityRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMaterializedViewsUtilityRequest) GoString() string {
	return s.String()
}

func (s *GetMaterializedViewsUtilityRequest) GetSinceCreated() *bool {
	return s.SinceCreated
}

func (s *GetMaterializedViewsUtilityRequest) SetSinceCreated(v bool) *GetMaterializedViewsUtilityRequest {
	s.SinceCreated = &v
	return s
}

func (s *GetMaterializedViewsUtilityRequest) Validate() error {
	return dara.Validate(s)
}

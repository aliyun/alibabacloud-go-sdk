// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterUtilityRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSinceCreated(v bool) *GetAutoClusterUtilityRequest
	GetSinceCreated() *bool
}

type GetAutoClusterUtilityRequest struct {
	// The scope of benefit statistics. A value of false indicates that the daily benefits from the latest batch of data are retrieved. A value of true indicates that the cumulative benefits since clustering was applied are retrieved. Default value: false.
	SinceCreated *bool `json:"sinceCreated,omitempty" xml:"sinceCreated,omitempty"`
}

func (s GetAutoClusterUtilityRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterUtilityRequest) GoString() string {
	return s.String()
}

func (s *GetAutoClusterUtilityRequest) GetSinceCreated() *bool {
	return s.SinceCreated
}

func (s *GetAutoClusterUtilityRequest) SetSinceCreated(v bool) *GetAutoClusterUtilityRequest {
	s.SinceCreated = &v
	return s
}

func (s *GetAutoClusterUtilityRequest) Validate() error {
	return dara.Validate(s)
}

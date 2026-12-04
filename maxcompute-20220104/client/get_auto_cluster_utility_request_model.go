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
	// Specifies the scope of benefit statistics. Valid values:
	//
	// - true: Retrieves the cumulative benefits since clustering was applied.
	//
	// - false: Retrieves the daily benefits from the latest batch of data.
	//
	// Default value: false.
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

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterEstimatedUtilityRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDate(v string) *GetAutoClusterEstimatedUtilityRequest
	GetDate() *string
}

type GetAutoClusterEstimatedUtilityRequest struct {
	// The date of the analysis batch in the yyyyMMdd format. If this parameter is not specified, the latest batch of the corresponding dataset is used.
	//
	// example:
	//
	// 20251123
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
}

func (s GetAutoClusterEstimatedUtilityRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterEstimatedUtilityRequest) GoString() string {
	return s.String()
}

func (s *GetAutoClusterEstimatedUtilityRequest) GetDate() *string {
	return s.Date
}

func (s *GetAutoClusterEstimatedUtilityRequest) SetDate(v string) *GetAutoClusterEstimatedUtilityRequest {
	s.Date = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityRequest) Validate() error {
	return dara.Validate(s)
}

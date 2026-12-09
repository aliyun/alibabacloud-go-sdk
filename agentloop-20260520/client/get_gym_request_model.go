// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGymRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIncludeAssets(v bool) *GetGymRequest
	GetIncludeAssets() *bool
}

type GetGymRequest struct {
	// Specifies whether to read the OSS snapshot and return gym.assets. Default value: false, which indicates that only metadata is read.
	//
	// example:
	//
	// false
	IncludeAssets *bool `json:"includeAssets,omitempty" xml:"includeAssets,omitempty"`
}

func (s GetGymRequest) String() string {
	return dara.Prettify(s)
}

func (s GetGymRequest) GoString() string {
	return s.String()
}

func (s *GetGymRequest) GetIncludeAssets() *bool {
	return s.IncludeAssets
}

func (s *GetGymRequest) SetIncludeAssets(v bool) *GetGymRequest {
	s.IncludeAssets = &v
	return s
}

func (s *GetGymRequest) Validate() error {
	return dara.Validate(s)
}

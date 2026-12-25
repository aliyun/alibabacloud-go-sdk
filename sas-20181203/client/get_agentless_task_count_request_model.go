// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentlessTaskCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetAgentlessTaskCountRequest
	GetResourceDirectoryAccountId() *int64
	SetTarget(v string) *GetAgentlessTaskCountRequest
	GetTarget() *string
	SetTargetType(v int32) *GetAgentlessTaskCountRequest
	GetTargetType() *int32
}

type GetAgentlessTaskCountRequest struct {
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The target instance.
	//
	// example:
	//
	// s-m5edddcwq7d57d******
	Target *string `json:"Target,omitempty" xml:"Target,omitempty"`
	// The detection target. Valid values:
	//
	// - **3**: User snapshot detection.
	//
	// - **4**: Custom image detection.
	//
	// example:
	//
	// 3
	TargetType *int32 `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
}

func (s GetAgentlessTaskCountRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAgentlessTaskCountRequest) GoString() string {
	return s.String()
}

func (s *GetAgentlessTaskCountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAgentlessTaskCountRequest) GetTarget() *string {
	return s.Target
}

func (s *GetAgentlessTaskCountRequest) GetTargetType() *int32 {
	return s.TargetType
}

func (s *GetAgentlessTaskCountRequest) SetResourceDirectoryAccountId(v int64) *GetAgentlessTaskCountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAgentlessTaskCountRequest) SetTarget(v string) *GetAgentlessTaskCountRequest {
	s.Target = &v
	return s
}

func (s *GetAgentlessTaskCountRequest) SetTargetType(v int32) *GetAgentlessTaskCountRequest {
	s.TargetType = &v
	return s
}

func (s *GetAgentlessTaskCountRequest) Validate() error {
	return dara.Validate(s)
}

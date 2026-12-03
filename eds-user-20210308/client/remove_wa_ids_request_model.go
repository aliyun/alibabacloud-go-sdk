// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveWaIdsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *RemoveWaIdsRequest
	GetBusinessChannel() *string
	SetPlatform(v string) *RemoveWaIdsRequest
	GetPlatform() *string
	SetWaIds(v []*int64) *RemoveWaIdsRequest
	GetWaIds() []*int64
}

type RemoveWaIdsRequest struct {
	// The business channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The platform to which the Wuying administrator belongs.
	//
	// example:
	//
	// AliyunConsole
	Platform *string `json:"Platform,omitempty" xml:"Platform,omitempty"`
	// The list of IDs of the Wuying administrators to remove.
	//
	// This parameter is required.
	WaIds []*int64 `json:"WaIds,omitempty" xml:"WaIds,omitempty" type:"Repeated"`
}

func (s RemoveWaIdsRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveWaIdsRequest) GoString() string {
	return s.String()
}

func (s *RemoveWaIdsRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *RemoveWaIdsRequest) GetPlatform() *string {
	return s.Platform
}

func (s *RemoveWaIdsRequest) GetWaIds() []*int64 {
	return s.WaIds
}

func (s *RemoveWaIdsRequest) SetBusinessChannel(v string) *RemoveWaIdsRequest {
	s.BusinessChannel = &v
	return s
}

func (s *RemoveWaIdsRequest) SetPlatform(v string) *RemoveWaIdsRequest {
	s.Platform = &v
	return s
}

func (s *RemoveWaIdsRequest) SetWaIds(v []*int64) *RemoveWaIdsRequest {
	s.WaIds = v
	return s
}

func (s *RemoveWaIdsRequest) Validate() error {
	return dara.Validate(s)
}

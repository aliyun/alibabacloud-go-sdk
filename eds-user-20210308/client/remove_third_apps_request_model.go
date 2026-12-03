// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveThirdAppsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppKeys(v []*string) *RemoveThirdAppsRequest
	GetAppKeys() []*string
	SetBusinessChannel(v string) *RemoveThirdAppsRequest
	GetBusinessChannel() *string
}

type RemoveThirdAppsRequest struct {
	// The list of third-party application identifiers to delete.
	AppKeys []*string `json:"AppKeys,omitempty" xml:"AppKeys,omitempty" type:"Repeated"`
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
}

func (s RemoveThirdAppsRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveThirdAppsRequest) GoString() string {
	return s.String()
}

func (s *RemoveThirdAppsRequest) GetAppKeys() []*string {
	return s.AppKeys
}

func (s *RemoveThirdAppsRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *RemoveThirdAppsRequest) SetAppKeys(v []*string) *RemoveThirdAppsRequest {
	s.AppKeys = v
	return s
}

func (s *RemoveThirdAppsRequest) SetBusinessChannel(v string) *RemoveThirdAppsRequest {
	s.BusinessChannel = &v
	return s
}

func (s *RemoveThirdAppsRequest) Validate() error {
	return dara.Validate(s)
}

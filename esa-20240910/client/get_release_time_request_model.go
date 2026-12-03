// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetReleaseTimeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *GetReleaseTimeRequest
	GetInstanceId() *string
}

type GetReleaseTimeRequest struct {
	// The security instance ID. It must be a DDoS security instance ID in the format of esa-ddos- and can be obtained by calling the ListDDoSInstances operation. Site instance IDs in the format of esa-site- are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// esa-ddos-2sdj**3s
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s GetReleaseTimeRequest) String() string {
	return dara.Prettify(s)
}

func (s GetReleaseTimeRequest) GoString() string {
	return s.String()
}

func (s *GetReleaseTimeRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetReleaseTimeRequest) SetInstanceId(v string) *GetReleaseTimeRequest {
	s.InstanceId = &v
	return s
}

func (s *GetReleaseTimeRequest) Validate() error {
	return dara.Validate(s)
}

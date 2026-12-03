// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddAutoCcBlacklistRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBlacklist(v string) *AddAutoCcBlacklistRequest
	GetBlacklist() *string
	SetExpireTime(v int32) *AddAutoCcBlacklistRequest
	GetExpireTime() *int32
	SetInstanceId(v string) *AddAutoCcBlacklistRequest
	GetInstanceId() *string
}

type AddAutoCcBlacklistRequest struct {
	// The details of the IP addresses to be added to the blacklist. The value is a JSON string in the following format:
	//
	// - **src**: String. Required. The IP address to be added to the blacklist.
	//
	// > You can manually add up to 2,000 IP addresses to the blacklist. Separate multiple IP addresses with spaces or line breaks.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"src":"198.51.XX.XX"},{"src":"198.52.XX.XX"}]
	Blacklist *string `json:"Blacklist,omitempty" xml:"Blacklist,omitempty"`
	// The expiration time of the blacklist. You can specify a custom value. Valid values: **300*	- to **604800**. Unit: seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 300
	ExpireTime *int32 `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The ID of the Anti-DDoS Pro or Anti-DDoS Premium instance.
	//
	// > You can call the **DescribeInstanceIds*	- operation to query the IDs of all Anti-DDoS Pro or Anti-DDoS Premium instances.
	//
	// This parameter is required.
	//
	// example:
	//
	// ddoscoo-cn-mp91j1ao****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s AddAutoCcBlacklistRequest) String() string {
	return dara.Prettify(s)
}

func (s AddAutoCcBlacklistRequest) GoString() string {
	return s.String()
}

func (s *AddAutoCcBlacklistRequest) GetBlacklist() *string {
	return s.Blacklist
}

func (s *AddAutoCcBlacklistRequest) GetExpireTime() *int32 {
	return s.ExpireTime
}

func (s *AddAutoCcBlacklistRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *AddAutoCcBlacklistRequest) SetBlacklist(v string) *AddAutoCcBlacklistRequest {
	s.Blacklist = &v
	return s
}

func (s *AddAutoCcBlacklistRequest) SetExpireTime(v int32) *AddAutoCcBlacklistRequest {
	s.ExpireTime = &v
	return s
}

func (s *AddAutoCcBlacklistRequest) SetInstanceId(v string) *AddAutoCcBlacklistRequest {
	s.InstanceId = &v
	return s
}

func (s *AddAutoCcBlacklistRequest) Validate() error {
	return dara.Validate(s)
}

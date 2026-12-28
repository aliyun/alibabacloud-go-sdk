// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSuspEventUserSettingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *DescribeSuspEventUserSettingRequest
	GetFrom() *string
	SetId(v int32) *DescribeSuspEventUserSettingRequest
	GetId() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeSuspEventUserSettingRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeSuspEventUserSettingRequest
	GetSourceIp() *string
}

type DescribeSuspEventUserSettingRequest struct {
	// The request source identifier. Set the value to **sas**.
	//
	// example:
	//
	// sas
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// The ID. You do not need to specify this parameter when you initiate a request.
	//
	// example:
	//
	// 123
	Id *int32 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address. You do not need to specify this parameter when you initiate a request.
	//
	// example:
	//
	// 127.0.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeSuspEventUserSettingRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSuspEventUserSettingRequest) GoString() string {
	return s.String()
}

func (s *DescribeSuspEventUserSettingRequest) GetFrom() *string {
	return s.From
}

func (s *DescribeSuspEventUserSettingRequest) GetId() *int32 {
	return s.Id
}

func (s *DescribeSuspEventUserSettingRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSuspEventUserSettingRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeSuspEventUserSettingRequest) SetFrom(v string) *DescribeSuspEventUserSettingRequest {
	s.From = &v
	return s
}

func (s *DescribeSuspEventUserSettingRequest) SetId(v int32) *DescribeSuspEventUserSettingRequest {
	s.Id = &v
	return s
}

func (s *DescribeSuspEventUserSettingRequest) SetResourceDirectoryAccountId(v int64) *DescribeSuspEventUserSettingRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSuspEventUserSettingRequest) SetSourceIp(v string) *DescribeSuspEventUserSettingRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeSuspEventUserSettingRequest) Validate() error {
	return dara.Validate(s)
}

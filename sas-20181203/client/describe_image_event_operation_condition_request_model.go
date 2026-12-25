// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageEventOperationConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEventType(v string) *DescribeImageEventOperationConditionRequest
	GetEventType() *string
	SetLang(v string) *DescribeImageEventOperationConditionRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeImageEventOperationConditionRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeImageEventOperationConditionRequest struct {
	// The alerting type. Valid values:
	//
	// - **sensitiveFile**: Sensitive file.
	//
	// example:
	//
	// sensitiveFile
	EventType *string `json:"EventType,omitempty" xml:"EventType,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member account in the resource directory, which is an Alibaba Cloud account ID.
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeImageEventOperationConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageEventOperationConditionRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageEventOperationConditionRequest) GetEventType() *string {
	return s.EventType
}

func (s *DescribeImageEventOperationConditionRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeImageEventOperationConditionRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageEventOperationConditionRequest) SetEventType(v string) *DescribeImageEventOperationConditionRequest {
	s.EventType = &v
	return s
}

func (s *DescribeImageEventOperationConditionRequest) SetLang(v string) *DescribeImageEventOperationConditionRequest {
	s.Lang = &v
	return s
}

func (s *DescribeImageEventOperationConditionRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageEventOperationConditionRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageEventOperationConditionRequest) Validate() error {
	return dara.Validate(s)
}

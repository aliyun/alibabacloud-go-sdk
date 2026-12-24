// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteOssScanConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *DeleteOssScanConfigRequest
	GetId() *int64
	SetResourceDirectoryAccountId(v int64) *DeleteOssScanConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteOssScanConfigRequest struct {
	// The configuration ID. You can call the [ListOssScanConfig](~~ListOssScanConfig~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1589
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > To obtain this parameter, invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteOssScanConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteOssScanConfigRequest) GoString() string {
	return s.String()
}

func (s *DeleteOssScanConfigRequest) GetId() *int64 {
	return s.Id
}

func (s *DeleteOssScanConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteOssScanConfigRequest) SetId(v int64) *DeleteOssScanConfigRequest {
	s.Id = &v
	return s
}

func (s *DeleteOssScanConfigRequest) SetResourceDirectoryAccountId(v int64) *DeleteOssScanConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteOssScanConfigRequest) Validate() error {
	return dara.Validate(s)
}

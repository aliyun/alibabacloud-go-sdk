// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetRegistryScanDayNumRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *SetRegistryScanDayNumRequest
	GetResourceDirectoryAccountId() *int64
	SetScanDayNum(v int32) *SetRegistryScanDayNumRequest
	GetScanDayNum() *int32
}

type SetRegistryScanDayNumRequest struct {
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies the number of days for the image scan scope.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ScanDayNum *int32 `json:"ScanDayNum,omitempty" xml:"ScanDayNum,omitempty"`
}

func (s SetRegistryScanDayNumRequest) String() string {
	return dara.Prettify(s)
}

func (s SetRegistryScanDayNumRequest) GoString() string {
	return s.String()
}

func (s *SetRegistryScanDayNumRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *SetRegistryScanDayNumRequest) GetScanDayNum() *int32 {
	return s.ScanDayNum
}

func (s *SetRegistryScanDayNumRequest) SetResourceDirectoryAccountId(v int64) *SetRegistryScanDayNumRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *SetRegistryScanDayNumRequest) SetScanDayNum(v int32) *SetRegistryScanDayNumRequest {
	s.ScanDayNum = &v
	return s
}

func (s *SetRegistryScanDayNumRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetImageScanNumInPeriodRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPastDay(v string) *GetImageScanNumInPeriodRequest
	GetPastDay() *string
	SetResourceDirectoryAccountId(v int64) *GetImageScanNumInPeriodRequest
	GetResourceDirectoryAccountId() *int64
}

type GetImageScanNumInPeriodRequest struct {
	// The number of days to query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7
	PastDay *string `json:"PastDay,omitempty" xml:"PastDay,omitempty"`
	// The ID of the member accounts in the resource folder. This is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetImageScanNumInPeriodRequest) String() string {
	return dara.Prettify(s)
}

func (s GetImageScanNumInPeriodRequest) GoString() string {
	return s.String()
}

func (s *GetImageScanNumInPeriodRequest) GetPastDay() *string {
	return s.PastDay
}

func (s *GetImageScanNumInPeriodRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetImageScanNumInPeriodRequest) SetPastDay(v string) *GetImageScanNumInPeriodRequest {
	s.PastDay = &v
	return s
}

func (s *GetImageScanNumInPeriodRequest) SetResourceDirectoryAccountId(v int64) *GetImageScanNumInPeriodRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetImageScanNumInPeriodRequest) Validate() error {
	return dara.Validate(s)
}

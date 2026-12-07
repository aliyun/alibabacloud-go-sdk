// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeThirdAppsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppKeys(v []*string) *DescribeThirdAppsRequest
	GetAppKeys() []*string
	SetBusinessChannel(v string) *DescribeThirdAppsRequest
	GetBusinessChannel() *string
	SetName(v string) *DescribeThirdAppsRequest
	GetName() *string
	SetPageNumber(v int32) *DescribeThirdAppsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeThirdAppsRequest
	GetPageSize() *int32
}

type DescribeThirdAppsRequest struct {
	// The list of identifiers used to filter third-party applications.
	AppKeys []*string `json:"AppKeys,omitempty" xml:"AppKeys,omitempty" type:"Repeated"`
	// The business channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The name used to filter third-party applications.
	//
	// example:
	//
	// Report Portal
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The page number to query.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of records to return on each page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s DescribeThirdAppsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeThirdAppsRequest) GoString() string {
	return s.String()
}

func (s *DescribeThirdAppsRequest) GetAppKeys() []*string {
	return s.AppKeys
}

func (s *DescribeThirdAppsRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *DescribeThirdAppsRequest) GetName() *string {
	return s.Name
}

func (s *DescribeThirdAppsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeThirdAppsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeThirdAppsRequest) SetAppKeys(v []*string) *DescribeThirdAppsRequest {
	s.AppKeys = v
	return s
}

func (s *DescribeThirdAppsRequest) SetBusinessChannel(v string) *DescribeThirdAppsRequest {
	s.BusinessChannel = &v
	return s
}

func (s *DescribeThirdAppsRequest) SetName(v string) *DescribeThirdAppsRequest {
	s.Name = &v
	return s
}

func (s *DescribeThirdAppsRequest) SetPageNumber(v int32) *DescribeThirdAppsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeThirdAppsRequest) SetPageSize(v int32) *DescribeThirdAppsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeThirdAppsRequest) Validate() error {
	return dara.Validate(s)
}

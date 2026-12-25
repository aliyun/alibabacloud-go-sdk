// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayNFSClientsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetClientInfoList(v *DescribeGatewayNFSClientsResponseBodyClientInfoList) *DescribeGatewayNFSClientsResponseBody
	GetClientInfoList() *DescribeGatewayNFSClientsResponseBodyClientInfoList
	SetCode(v string) *DescribeGatewayNFSClientsResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeGatewayNFSClientsResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeGatewayNFSClientsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeGatewayNFSClientsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeGatewayNFSClientsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewayNFSClientsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DescribeGatewayNFSClientsResponseBody
	GetTotalCount() *int32
	SetVersion3Enabled(v bool) *DescribeGatewayNFSClientsResponseBody
	GetVersion3Enabled() *bool
	SetVersion40Enabled(v bool) *DescribeGatewayNFSClientsResponseBody
	GetVersion40Enabled() *bool
	SetVersion41Enabled(v bool) *DescribeGatewayNFSClientsResponseBody
	GetVersion41Enabled() *bool
}

type DescribeGatewayNFSClientsResponseBody struct {
	ClientInfoList *DescribeGatewayNFSClientsResponseBodyClientInfoList `json:"ClientInfoList,omitempty" xml:"ClientInfoList,omitempty" type:"Struct"`
	// The status code. The status code 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number of the returned page.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// F694EBF3-59AB-1DDD-B5B4-87CB7D6A****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. Valid values:
	//
	// - true: The request was successful.
	//
	// - false: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of clients.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// Indicates whether the gateway supports NFS v3 mounts. Valid values:
	//
	// - true: The gateway supports NFS v3 mounts.
	//
	// - false: The gateway does not support NFS v3 mounts.
	//
	// example:
	//
	// true
	Version3Enabled *bool `json:"Version3Enabled,omitempty" xml:"Version3Enabled,omitempty"`
	// Indicates whether the gateway supports NFS v4.0 mounts. Valid values:
	//
	// - true: The gateway supports NFS v4.0 mounts.
	//
	// - false: The gateway does not support NFS v4.0 mounts.
	//
	// example:
	//
	// true
	Version40Enabled *bool `json:"Version40Enabled,omitempty" xml:"Version40Enabled,omitempty"`
	// Indicates whether the gateway supports NFS v4.1 mounts. Valid values:
	//
	// - true: The gateway supports NFS v4.1 mounts.
	//
	// - false: The gateway does not support NFS v4.1 mounts.
	//
	// example:
	//
	// false
	Version41Enabled *bool `json:"Version41Enabled,omitempty" xml:"Version41Enabled,omitempty"`
}

func (s DescribeGatewayNFSClientsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayNFSClientsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayNFSClientsResponseBody) GetClientInfoList() *DescribeGatewayNFSClientsResponseBodyClientInfoList {
	return s.ClientInfoList
}

func (s *DescribeGatewayNFSClientsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayNFSClientsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayNFSClientsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeGatewayNFSClientsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeGatewayNFSClientsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayNFSClientsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayNFSClientsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeGatewayNFSClientsResponseBody) GetVersion3Enabled() *bool {
	return s.Version3Enabled
}

func (s *DescribeGatewayNFSClientsResponseBody) GetVersion40Enabled() *bool {
	return s.Version40Enabled
}

func (s *DescribeGatewayNFSClientsResponseBody) GetVersion41Enabled() *bool {
	return s.Version41Enabled
}

func (s *DescribeGatewayNFSClientsResponseBody) SetClientInfoList(v *DescribeGatewayNFSClientsResponseBodyClientInfoList) *DescribeGatewayNFSClientsResponseBody {
	s.ClientInfoList = v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBody) SetCode(v string) *DescribeGatewayNFSClientsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBody) SetMessage(v string) *DescribeGatewayNFSClientsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBody) SetPageNumber(v int32) *DescribeGatewayNFSClientsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBody) SetPageSize(v int32) *DescribeGatewayNFSClientsResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBody) SetRequestId(v string) *DescribeGatewayNFSClientsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBody) SetSuccess(v bool) *DescribeGatewayNFSClientsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBody) SetTotalCount(v int32) *DescribeGatewayNFSClientsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBody) SetVersion3Enabled(v bool) *DescribeGatewayNFSClientsResponseBody {
	s.Version3Enabled = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBody) SetVersion40Enabled(v bool) *DescribeGatewayNFSClientsResponseBody {
	s.Version40Enabled = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBody) SetVersion41Enabled(v bool) *DescribeGatewayNFSClientsResponseBody {
	s.Version41Enabled = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBody) Validate() error {
	if s.ClientInfoList != nil {
		if err := s.ClientInfoList.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeGatewayNFSClientsResponseBodyClientInfoList struct {
	ClientInfo []*DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo `json:"ClientInfo,omitempty" xml:"ClientInfo,omitempty" type:"Repeated"`
}

func (s DescribeGatewayNFSClientsResponseBodyClientInfoList) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayNFSClientsResponseBodyClientInfoList) GoString() string {
	return s.String()
}

func (s *DescribeGatewayNFSClientsResponseBodyClientInfoList) GetClientInfo() []*DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo {
	return s.ClientInfo
}

func (s *DescribeGatewayNFSClientsResponseBodyClientInfoList) SetClientInfo(v []*DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo) *DescribeGatewayNFSClientsResponseBodyClientInfoList {
	s.ClientInfo = v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBodyClientInfoList) Validate() error {
	if s.ClientInfo != nil {
		for _, item := range s.ClientInfo {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo struct {
	ClientIpAddr *string `json:"ClientIpAddr,omitempty" xml:"ClientIpAddr,omitempty"`
	HasNFSv3     *bool   `json:"HasNFSv3,omitempty" xml:"HasNFSv3,omitempty"`
	HasNFSv40    *bool   `json:"HasNFSv40,omitempty" xml:"HasNFSv40,omitempty"`
	HasNFSv41    *bool   `json:"HasNFSv41,omitempty" xml:"HasNFSv41,omitempty"`
}

func (s DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo) GoString() string {
	return s.String()
}

func (s *DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo) GetClientIpAddr() *string {
	return s.ClientIpAddr
}

func (s *DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo) GetHasNFSv3() *bool {
	return s.HasNFSv3
}

func (s *DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo) GetHasNFSv40() *bool {
	return s.HasNFSv40
}

func (s *DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo) GetHasNFSv41() *bool {
	return s.HasNFSv41
}

func (s *DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo) SetClientIpAddr(v string) *DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo {
	s.ClientIpAddr = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo) SetHasNFSv3(v bool) *DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo {
	s.HasNFSv3 = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo) SetHasNFSv40(v bool) *DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo {
	s.HasNFSv40 = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo) SetHasNFSv41(v bool) *DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo {
	s.HasNFSv41 = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponseBodyClientInfoListClientInfo) Validate() error {
	return dara.Validate(s)
}

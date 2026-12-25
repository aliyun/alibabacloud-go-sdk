// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewaySMBClientsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetClientInfoList(v *DescribeGatewaySMBClientsResponseBodyClientInfoList) *DescribeGatewaySMBClientsResponseBody
	GetClientInfoList() *DescribeGatewaySMBClientsResponseBodyClientInfoList
	SetCode(v string) *DescribeGatewaySMBClientsResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeGatewaySMBClientsResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeGatewaySMBClientsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeGatewaySMBClientsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeGatewaySMBClientsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewaySMBClientsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DescribeGatewaySMBClientsResponseBody
	GetTotalCount() *int32
}

type DescribeGatewaySMBClientsResponseBody struct {
	ClientInfoList *DescribeGatewaySMBClientsResponseBodyClientInfoList `json:"ClientInfoList,omitempty" xml:"ClientInfoList,omitempty" type:"Struct"`
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The request result description.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 89398CFB-4EB6-4C7E-BB3C-EF213A***
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: Successful.
	//
	// - false: Failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of SMB clients.
	//
	// example:
	//
	// 2
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeGatewaySMBClientsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaySMBClientsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewaySMBClientsResponseBody) GetClientInfoList() *DescribeGatewaySMBClientsResponseBodyClientInfoList {
	return s.ClientInfoList
}

func (s *DescribeGatewaySMBClientsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewaySMBClientsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewaySMBClientsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeGatewaySMBClientsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeGatewaySMBClientsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewaySMBClientsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewaySMBClientsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeGatewaySMBClientsResponseBody) SetClientInfoList(v *DescribeGatewaySMBClientsResponseBodyClientInfoList) *DescribeGatewaySMBClientsResponseBody {
	s.ClientInfoList = v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBody) SetCode(v string) *DescribeGatewaySMBClientsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBody) SetMessage(v string) *DescribeGatewaySMBClientsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBody) SetPageNumber(v int32) *DescribeGatewaySMBClientsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBody) SetPageSize(v int32) *DescribeGatewaySMBClientsResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBody) SetRequestId(v string) *DescribeGatewaySMBClientsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBody) SetSuccess(v bool) *DescribeGatewaySMBClientsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBody) SetTotalCount(v int32) *DescribeGatewaySMBClientsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBody) Validate() error {
	if s.ClientInfoList != nil {
		if err := s.ClientInfoList.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeGatewaySMBClientsResponseBodyClientInfoList struct {
	ClientInfo []*DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo `json:"ClientInfo,omitempty" xml:"ClientInfo,omitempty" type:"Repeated"`
}

func (s DescribeGatewaySMBClientsResponseBodyClientInfoList) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaySMBClientsResponseBodyClientInfoList) GoString() string {
	return s.String()
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoList) GetClientInfo() []*DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo {
	return s.ClientInfo
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoList) SetClientInfo(v []*DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) *DescribeGatewaySMBClientsResponseBodyClientInfoList {
	s.ClientInfo = v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoList) Validate() error {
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

type DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo struct {
	ClientIpAddr    *string `json:"ClientIpAddr,omitempty" xml:"ClientIpAddr,omitempty"`
	Group           *string `json:"Group,omitempty" xml:"Group,omitempty"`
	ProtocolVersion *string `json:"ProtocolVersion,omitempty" xml:"ProtocolVersion,omitempty"`
	Signing         *string `json:"Signing,omitempty" xml:"Signing,omitempty"`
	Username        *string `json:"Username,omitempty" xml:"Username,omitempty"`
}

func (s DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) GoString() string {
	return s.String()
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) GetClientIpAddr() *string {
	return s.ClientIpAddr
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) GetGroup() *string {
	return s.Group
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) GetSigning() *string {
	return s.Signing
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) GetUsername() *string {
	return s.Username
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) SetClientIpAddr(v string) *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo {
	s.ClientIpAddr = &v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) SetGroup(v string) *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo {
	s.Group = &v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) SetProtocolVersion(v string) *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo {
	s.ProtocolVersion = &v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) SetSigning(v string) *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo {
	s.Signing = &v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) SetUsername(v string) *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo {
	s.Username = &v
	return s
}

func (s *DescribeGatewaySMBClientsResponseBodyClientInfoListClientInfo) Validate() error {
	return dara.Validate(s)
}

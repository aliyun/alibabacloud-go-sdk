// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeApiListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetApiList(v []*DescribeApiListResponseBodyApiList) *DescribeApiListResponseBody
	GetApiList() []*DescribeApiListResponseBodyApiList
	SetRequestId(v string) *DescribeApiListResponseBody
	GetRequestId() *string
}

type DescribeApiListResponseBody struct {
	// The information about the service.
	ApiList []*DescribeApiListResponseBodyApiList `json:"ApiList,omitempty" xml:"ApiList,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 4A15D31E-B38B-5F7F-8DC0-1C74408875AA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeApiListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeApiListResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeApiListResponseBody) GetApiList() []*DescribeApiListResponseBodyApiList {
	return s.ApiList
}

func (s *DescribeApiListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeApiListResponseBody) SetApiList(v []*DescribeApiListResponseBodyApiList) *DescribeApiListResponseBody {
	s.ApiList = v
	return s
}

func (s *DescribeApiListResponseBody) SetRequestId(v string) *DescribeApiListResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeApiListResponseBody) Validate() error {
	if s.ApiList != nil {
		for _, item := range s.ApiList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeApiListResponseBodyApiList struct {
	// The link to the API references of the Alibaba Cloud service.
	//
	// example:
	//
	// https://xxxxx
	DocUrl *string `json:"DocUrl,omitempty" xml:"DocUrl,omitempty"`
	// example:
	//
	// false
	HideFlag *bool `json:"HideFlag,omitempty" xml:"HideFlag,omitempty"`
	// The POP code of the Alibaba Cloud service.
	//
	// example:
	//
	// Sas
	PopCode *string `json:"PopCode,omitempty" xml:"PopCode,omitempty"`
	// The name of the Alibaba Cloud service.
	//
	// example:
	//
	// Cloud Security Center
	ProductName *string `json:"ProductName,omitempty" xml:"ProductName,omitempty"`
	// example:
	//
	// {"default":"https://api.example.com","full":"https://api.example.com/v1"}
	RequestUrl map[string]interface{} `json:"RequestUrl,omitempty" xml:"RequestUrl,omitempty"`
}

func (s DescribeApiListResponseBodyApiList) String() string {
	return dara.Prettify(s)
}

func (s DescribeApiListResponseBodyApiList) GoString() string {
	return s.String()
}

func (s *DescribeApiListResponseBodyApiList) GetDocUrl() *string {
	return s.DocUrl
}

func (s *DescribeApiListResponseBodyApiList) GetHideFlag() *bool {
	return s.HideFlag
}

func (s *DescribeApiListResponseBodyApiList) GetPopCode() *string {
	return s.PopCode
}

func (s *DescribeApiListResponseBodyApiList) GetProductName() *string {
	return s.ProductName
}

func (s *DescribeApiListResponseBodyApiList) GetRequestUrl() map[string]interface{} {
	return s.RequestUrl
}

func (s *DescribeApiListResponseBodyApiList) SetDocUrl(v string) *DescribeApiListResponseBodyApiList {
	s.DocUrl = &v
	return s
}

func (s *DescribeApiListResponseBodyApiList) SetHideFlag(v bool) *DescribeApiListResponseBodyApiList {
	s.HideFlag = &v
	return s
}

func (s *DescribeApiListResponseBodyApiList) SetPopCode(v string) *DescribeApiListResponseBodyApiList {
	s.PopCode = &v
	return s
}

func (s *DescribeApiListResponseBodyApiList) SetProductName(v string) *DescribeApiListResponseBodyApiList {
	s.ProductName = &v
	return s
}

func (s *DescribeApiListResponseBodyApiList) SetRequestUrl(v map[string]interface{}) *DescribeApiListResponseBodyApiList {
	s.RequestUrl = v
	return s
}

func (s *DescribeApiListResponseBodyApiList) Validate() error {
	return dara.Validate(s)
}

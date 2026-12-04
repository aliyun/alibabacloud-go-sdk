// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCommonLogFieldsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetLogFieldList(v []*DescribeCommonLogFieldsResponseBodyLogFieldList) *DescribeCommonLogFieldsResponseBody
	GetLogFieldList() []*DescribeCommonLogFieldsResponseBodyLogFieldList
	SetRequestId(v string) *DescribeCommonLogFieldsResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *DescribeCommonLogFieldsResponseBody
	GetTotalCount() *int64
}

type DescribeCommonLogFieldsResponseBody struct {
	// The list of log fields.
	LogFieldList []*DescribeCommonLogFieldsResponseBodyLogFieldList `json:"LogFieldList,omitempty" xml:"LogFieldList,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// AB0775EB-2594-598A-97E1-51B1*******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of log fields.
	//
	// example:
	//
	// 6
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeCommonLogFieldsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeCommonLogFieldsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeCommonLogFieldsResponseBody) GetLogFieldList() []*DescribeCommonLogFieldsResponseBodyLogFieldList {
	return s.LogFieldList
}

func (s *DescribeCommonLogFieldsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeCommonLogFieldsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeCommonLogFieldsResponseBody) SetLogFieldList(v []*DescribeCommonLogFieldsResponseBodyLogFieldList) *DescribeCommonLogFieldsResponseBody {
	s.LogFieldList = v
	return s
}

func (s *DescribeCommonLogFieldsResponseBody) SetRequestId(v string) *DescribeCommonLogFieldsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeCommonLogFieldsResponseBody) SetTotalCount(v int64) *DescribeCommonLogFieldsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeCommonLogFieldsResponseBody) Validate() error {
	if s.LogFieldList != nil {
		for _, item := range s.LogFieldList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeCommonLogFieldsResponseBodyLogFieldList struct {
	// Indicates whether the log field is a default field.
	//
	// - **true**: The log field is a default field.
	//
	// - **false**: The log field is not a default field.
	//
	// example:
	//
	// true
	IsDefault *bool `json:"IsDefault,omitempty" xml:"IsDefault,omitempty"`
	// Specifies whether the log field is required.
	//
	// - **true**: The log field is required.
	//
	// - **false**: The log field is not required.
	//
	// example:
	//
	// true
	IsRequired *bool `json:"IsRequired,omitempty" xml:"IsRequired,omitempty"`
	// The log field.
	//
	// > For more information about the meanings of specific log fields, see the **WAF official documentation*	- ([**Log field descriptions**](https://www.alibabacloud.com/help/en/waf/web-application-firewall-3-0/user-guide/fields-in-logs)).
	//
	// example:
	//
	// final_action
	LogKey *string `json:"LogKey,omitempty" xml:"LogKey,omitempty"`
	// The status of the log field. Valid values:
	//
	// - **0**: offline.
	//
	// - **1**: online or in use.
	//
	// - **2**: pending offline.
	//
	// - **3**: pending online.
	//
	// example:
	//
	// 1
	LogKeyStatus *int32 `json:"LogKeyStatus,omitempty" xml:"LogKeyStatus,omitempty"`
	// Deprecated
	//
	// The status of the log field. Valid values:
	//
	// - **0**: offline.
	//
	// - **1**: online or in use.
	//
	// - **2**: pending offline.
	//
	// - **3**: pending online.
	//
	// example:
	//
	// false
	Status *bool `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeCommonLogFieldsResponseBodyLogFieldList) String() string {
	return dara.Prettify(s)
}

func (s DescribeCommonLogFieldsResponseBodyLogFieldList) GoString() string {
	return s.String()
}

func (s *DescribeCommonLogFieldsResponseBodyLogFieldList) GetIsDefault() *bool {
	return s.IsDefault
}

func (s *DescribeCommonLogFieldsResponseBodyLogFieldList) GetIsRequired() *bool {
	return s.IsRequired
}

func (s *DescribeCommonLogFieldsResponseBodyLogFieldList) GetLogKey() *string {
	return s.LogKey
}

func (s *DescribeCommonLogFieldsResponseBodyLogFieldList) GetLogKeyStatus() *int32 {
	return s.LogKeyStatus
}

func (s *DescribeCommonLogFieldsResponseBodyLogFieldList) GetStatus() *bool {
	return s.Status
}

func (s *DescribeCommonLogFieldsResponseBodyLogFieldList) SetIsDefault(v bool) *DescribeCommonLogFieldsResponseBodyLogFieldList {
	s.IsDefault = &v
	return s
}

func (s *DescribeCommonLogFieldsResponseBodyLogFieldList) SetIsRequired(v bool) *DescribeCommonLogFieldsResponseBodyLogFieldList {
	s.IsRequired = &v
	return s
}

func (s *DescribeCommonLogFieldsResponseBodyLogFieldList) SetLogKey(v string) *DescribeCommonLogFieldsResponseBodyLogFieldList {
	s.LogKey = &v
	return s
}

func (s *DescribeCommonLogFieldsResponseBodyLogFieldList) SetLogKeyStatus(v int32) *DescribeCommonLogFieldsResponseBodyLogFieldList {
	s.LogKeyStatus = &v
	return s
}

func (s *DescribeCommonLogFieldsResponseBodyLogFieldList) SetStatus(v bool) *DescribeCommonLogFieldsResponseBodyLogFieldList {
	s.Status = &v
	return s
}

func (s *DescribeCommonLogFieldsResponseBodyLogFieldList) Validate() error {
	return dara.Validate(s)
}

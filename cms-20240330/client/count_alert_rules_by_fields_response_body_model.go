// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountAlertRulesByFieldsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v map[string]map[string]interface{}) *CountAlertRulesByFieldsResponseBody
	GetData() map[string]map[string]interface{}
	SetRequestId(v string) *CountAlertRulesByFieldsResponseBody
	GetRequestId() *string
	SetTotalCount(v string) *CountAlertRulesByFieldsResponseBody
	GetTotalCount() *string
}

type CountAlertRulesByFieldsResponseBody struct {
	// The key is the name of the field used for grouping.
	//
	// example:
	//
	// {"level":{"CRITICAL":1}}
	Data map[string]map[string]interface{} `json:"data,omitempty" xml:"data,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 8FDE2569-626B-5176-9844-28877A*****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of rules that meet the query conditions.
	//
	// example:
	//
	// 66
	TotalCount *string `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s CountAlertRulesByFieldsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CountAlertRulesByFieldsResponseBody) GoString() string {
	return s.String()
}

func (s *CountAlertRulesByFieldsResponseBody) GetData() map[string]map[string]interface{} {
	return s.Data
}

func (s *CountAlertRulesByFieldsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CountAlertRulesByFieldsResponseBody) GetTotalCount() *string {
	return s.TotalCount
}

func (s *CountAlertRulesByFieldsResponseBody) SetData(v map[string]map[string]interface{}) *CountAlertRulesByFieldsResponseBody {
	s.Data = v
	return s
}

func (s *CountAlertRulesByFieldsResponseBody) SetRequestId(v string) *CountAlertRulesByFieldsResponseBody {
	s.RequestId = &v
	return s
}

func (s *CountAlertRulesByFieldsResponseBody) SetTotalCount(v string) *CountAlertRulesByFieldsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *CountAlertRulesByFieldsResponseBody) Validate() error {
	return dara.Validate(s)
}

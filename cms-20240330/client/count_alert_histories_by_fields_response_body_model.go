// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountAlertHistoriesByFieldsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v map[string]map[string]interface{}) *CountAlertHistoriesByFieldsResponseBody
	GetData() map[string]map[string]interface{}
	SetRequestId(v string) *CountAlertHistoriesByFieldsResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *CountAlertHistoriesByFieldsResponseBody
	GetTotalCount() *int64
}

type CountAlertHistoriesByFieldsResponseBody struct {
	// The aggregation data. The key is the name of the field used for grouping.
	//
	// example:
	//
	// {"workspace":{"test2":15}}
	Data map[string]map[string]interface{} `json:"data,omitempty" xml:"data,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 350779DC-980D-58FD-BECB-D2275D2487CA
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of alert history records that meet the query conditions.
	//
	// example:
	//
	// 6370
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s CountAlertHistoriesByFieldsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CountAlertHistoriesByFieldsResponseBody) GoString() string {
	return s.String()
}

func (s *CountAlertHistoriesByFieldsResponseBody) GetData() map[string]map[string]interface{} {
	return s.Data
}

func (s *CountAlertHistoriesByFieldsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CountAlertHistoriesByFieldsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *CountAlertHistoriesByFieldsResponseBody) SetData(v map[string]map[string]interface{}) *CountAlertHistoriesByFieldsResponseBody {
	s.Data = v
	return s
}

func (s *CountAlertHistoriesByFieldsResponseBody) SetRequestId(v string) *CountAlertHistoriesByFieldsResponseBody {
	s.RequestId = &v
	return s
}

func (s *CountAlertHistoriesByFieldsResponseBody) SetTotalCount(v int64) *CountAlertHistoriesByFieldsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *CountAlertHistoriesByFieldsResponseBody) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPutIncidentCommandResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v interface{}) *PutIncidentCommandResponseBody
	GetData() interface{}
	SetDataList(v []interface{}) *PutIncidentCommandResponseBody
	GetDataList() []interface{}
	SetMaxResults(v int64) *PutIncidentCommandResponseBody
	GetMaxResults() *int64
	SetNextToken(v string) *PutIncidentCommandResponseBody
	GetNextToken() *string
	SetRequestId(v string) *PutIncidentCommandResponseBody
	GetRequestId() *string
	SetTotalLong(v int64) *PutIncidentCommandResponseBody
	GetTotalLong() *int64
}

type PutIncidentCommandResponseBody struct {
	// The business return value of the command. The specific content varies depending on the command. When the `CLAIM` command is executed successfully, the value is a JSON string that contains the updated event information.
	//
	// example:
	//
	// "{\"incidentUuid\":\"incident-0123456789abcdefghijklmno3-1j8abcde0\",\"state\":\"acknowledged\"}"
	Data interface{} `json:"data,omitempty" xml:"data,omitempty"`
	// The results returned on the current page for a list query command. When the `LIST_INCIDENTS` command is executed, this field contains the event records on the current page that match the query conditions.
	DataList []interface{} `json:"dataList,omitempty" xml:"dataList,omitempty" type:"Repeated"`
	// The maximum number of entries to return per page during paging in the current paged query. When the `LIST_INCIDENTS` command is executed, the default value is 20 if no positive integer is specified, and the maximum value is 100.
	//
	// example:
	//
	// 20
	MaxResults *int64 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The cursor used to continue paging in a paged query. For example, when the `LIST_INCIDENTS` command is executed, you can pass the cursor returned in the response to the `commandContent.nextToken` field of the same query to request subsequent results.
	//
	// example:
	//
	// ZXhhbXBsZS1wYWdlLWN1cnNvcg==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 123e4567-e89b-42d3-a456-426614174000
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of records that match the conditional criteria during paging in a paged query.
	//
	// example:
	//
	// 42
	TotalLong *int64 `json:"totalLong,omitempty" xml:"totalLong,omitempty"`
}

func (s PutIncidentCommandResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PutIncidentCommandResponseBody) GoString() string {
	return s.String()
}

func (s *PutIncidentCommandResponseBody) GetData() interface{} {
	return s.Data
}

func (s *PutIncidentCommandResponseBody) GetDataList() []interface{} {
	return s.DataList
}

func (s *PutIncidentCommandResponseBody) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *PutIncidentCommandResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *PutIncidentCommandResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PutIncidentCommandResponseBody) GetTotalLong() *int64 {
	return s.TotalLong
}

func (s *PutIncidentCommandResponseBody) SetData(v interface{}) *PutIncidentCommandResponseBody {
	s.Data = v
	return s
}

func (s *PutIncidentCommandResponseBody) SetDataList(v []interface{}) *PutIncidentCommandResponseBody {
	s.DataList = v
	return s
}

func (s *PutIncidentCommandResponseBody) SetMaxResults(v int64) *PutIncidentCommandResponseBody {
	s.MaxResults = &v
	return s
}

func (s *PutIncidentCommandResponseBody) SetNextToken(v string) *PutIncidentCommandResponseBody {
	s.NextToken = &v
	return s
}

func (s *PutIncidentCommandResponseBody) SetRequestId(v string) *PutIncidentCommandResponseBody {
	s.RequestId = &v
	return s
}

func (s *PutIncidentCommandResponseBody) SetTotalLong(v int64) *PutIncidentCommandResponseBody {
	s.TotalLong = &v
	return s
}

func (s *PutIncidentCommandResponseBody) Validate() error {
	return dara.Validate(s)
}

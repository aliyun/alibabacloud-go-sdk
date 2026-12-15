// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHotSpotUniqListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetHotSpotUniqListResponseBody
	GetCode() *string
	SetData(v *GetHotSpotUniqListResponseBodyData) *GetHotSpotUniqListResponseBody
	GetData() *GetHotSpotUniqListResponseBodyData
	SetMessage(v string) *GetHotSpotUniqListResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetHotSpotUniqListResponseBody
	GetRequestId() *string
	SetSuccess(v string) *GetHotSpotUniqListResponseBody
	GetSuccess() *string
}

type GetHotSpotUniqListResponseBody struct {
	// The status code.
	//
	// - `code == Success`: The authorization is successful.
	//
	// - Other status codes indicate that the authorization failed. If the authorization fails, check the `message` field for the detailed fault message.
	//
	// example:
	//
	// Success
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The response data.
	Data *GetHotSpotUniqListResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 2D693121-C925-5154-8DF6-C09A8B369822
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the API call is successful.
	//
	// example:
	//
	// true
	Success *string `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetHotSpotUniqListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetHotSpotUniqListResponseBody) GoString() string {
	return s.String()
}

func (s *GetHotSpotUniqListResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetHotSpotUniqListResponseBody) GetData() *GetHotSpotUniqListResponseBodyData {
	return s.Data
}

func (s *GetHotSpotUniqListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetHotSpotUniqListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetHotSpotUniqListResponseBody) GetSuccess() *string {
	return s.Success
}

func (s *GetHotSpotUniqListResponseBody) SetCode(v string) *GetHotSpotUniqListResponseBody {
	s.Code = &v
	return s
}

func (s *GetHotSpotUniqListResponseBody) SetData(v *GetHotSpotUniqListResponseBodyData) *GetHotSpotUniqListResponseBody {
	s.Data = v
	return s
}

func (s *GetHotSpotUniqListResponseBody) SetMessage(v string) *GetHotSpotUniqListResponseBody {
	s.Message = &v
	return s
}

func (s *GetHotSpotUniqListResponseBody) SetRequestId(v string) *GetHotSpotUniqListResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetHotSpotUniqListResponseBody) SetSuccess(v string) *GetHotSpotUniqListResponseBody {
	s.Success = &v
	return s
}

func (s *GetHotSpotUniqListResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetHotSpotUniqListResponseBodyData struct {
	// The name of the queried pod.
	//
	// example:
	//
	// sm-20--ee233716-be50-4fe5-83fb-b75ab0476105
	Cgroup *string `json:"cgroup,omitempty" xml:"cgroup,omitempty"`
	// The list of data names.
	Columns []*string `json:"columns,omitempty" xml:"columns,omitempty" type:"Repeated"`
	// The scope of the queried pods.
	//
	// example:
	//
	// all
	PodScope *string `json:"podScope,omitempty" xml:"podScope,omitempty"`
	// The name of the queried table.
	//
	// example:
	//
	// prof_atp_java
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
	// The list of data values.
	Values []*string `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s GetHotSpotUniqListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetHotSpotUniqListResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetHotSpotUniqListResponseBodyData) GetCgroup() *string {
	return s.Cgroup
}

func (s *GetHotSpotUniqListResponseBodyData) GetColumns() []*string {
	return s.Columns
}

func (s *GetHotSpotUniqListResponseBodyData) GetPodScope() *string {
	return s.PodScope
}

func (s *GetHotSpotUniqListResponseBodyData) GetTable() *string {
	return s.Table
}

func (s *GetHotSpotUniqListResponseBodyData) GetValues() []*string {
	return s.Values
}

func (s *GetHotSpotUniqListResponseBodyData) SetCgroup(v string) *GetHotSpotUniqListResponseBodyData {
	s.Cgroup = &v
	return s
}

func (s *GetHotSpotUniqListResponseBodyData) SetColumns(v []*string) *GetHotSpotUniqListResponseBodyData {
	s.Columns = v
	return s
}

func (s *GetHotSpotUniqListResponseBodyData) SetPodScope(v string) *GetHotSpotUniqListResponseBodyData {
	s.PodScope = &v
	return s
}

func (s *GetHotSpotUniqListResponseBodyData) SetTable(v string) *GetHotSpotUniqListResponseBodyData {
	s.Table = &v
	return s
}

func (s *GetHotSpotUniqListResponseBodyData) SetValues(v []*string) *GetHotSpotUniqListResponseBodyData {
	s.Values = v
	return s
}

func (s *GetHotSpotUniqListResponseBodyData) Validate() error {
	return dara.Validate(s)
}

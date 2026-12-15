// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHotspotTrackingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetHotspotTrackingResponseBody
	GetCode() *string
	SetData(v *GetHotspotTrackingResponseBodyData) *GetHotspotTrackingResponseBody
	GetData() *GetHotspotTrackingResponseBodyData
	SetMessage(v string) *GetHotspotTrackingResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetHotspotTrackingResponseBody
	GetRequestId() *string
}

type GetHotspotTrackingResponseBody struct {
	// The error code.
	//
	// example:
	//
	// SysomOpenAPI.ServerError
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The response data.
	Data *GetHotspotTrackingResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The response message.
	//
	// example:
	//
	// Success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 2D693121-C925-5154-8DF6-C09A8B369822
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetHotspotTrackingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetHotspotTrackingResponseBody) GoString() string {
	return s.String()
}

func (s *GetHotspotTrackingResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetHotspotTrackingResponseBody) GetData() *GetHotspotTrackingResponseBodyData {
	return s.Data
}

func (s *GetHotspotTrackingResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetHotspotTrackingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetHotspotTrackingResponseBody) SetCode(v string) *GetHotspotTrackingResponseBody {
	s.Code = &v
	return s
}

func (s *GetHotspotTrackingResponseBody) SetData(v *GetHotspotTrackingResponseBodyData) *GetHotspotTrackingResponseBody {
	s.Data = v
	return s
}

func (s *GetHotspotTrackingResponseBody) SetMessage(v string) *GetHotspotTrackingResponseBody {
	s.Message = &v
	return s
}

func (s *GetHotspotTrackingResponseBody) SetRequestId(v string) *GetHotspotTrackingResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetHotspotTrackingResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetHotspotTrackingResponseBodyData struct {
	// The name of the pod to query.
	//
	// example:
	//
	// sm-20--ee233716-be50-4fe5-83fb-b75ab0476105
	Cgroup *string `json:"cgroup,omitempty" xml:"cgroup,omitempty"`
	// The flame graph data.
	Flame *GetHotspotTrackingResponseBodyDataFlame `json:"flame,omitempty" xml:"flame,omitempty" type:"Struct"`
	// The pod scope for the query.
	//
	// example:
	//
	// all
	PodScope *string `json:"podScope,omitempty" xml:"podScope,omitempty"`
	// The list of data.
	Series *GetHotspotTrackingResponseBodyDataSeries `json:"series,omitempty" xml:"series,omitempty" type:"Struct"`
	// The name of the table to query.
	//
	// example:
	//
	// prof_atp_java
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
}

func (s GetHotspotTrackingResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetHotspotTrackingResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetHotspotTrackingResponseBodyData) GetCgroup() *string {
	return s.Cgroup
}

func (s *GetHotspotTrackingResponseBodyData) GetFlame() *GetHotspotTrackingResponseBodyDataFlame {
	return s.Flame
}

func (s *GetHotspotTrackingResponseBodyData) GetPodScope() *string {
	return s.PodScope
}

func (s *GetHotspotTrackingResponseBodyData) GetSeries() *GetHotspotTrackingResponseBodyDataSeries {
	return s.Series
}

func (s *GetHotspotTrackingResponseBodyData) GetTable() *string {
	return s.Table
}

func (s *GetHotspotTrackingResponseBodyData) SetCgroup(v string) *GetHotspotTrackingResponseBodyData {
	s.Cgroup = &v
	return s
}

func (s *GetHotspotTrackingResponseBodyData) SetFlame(v *GetHotspotTrackingResponseBodyDataFlame) *GetHotspotTrackingResponseBodyData {
	s.Flame = v
	return s
}

func (s *GetHotspotTrackingResponseBodyData) SetPodScope(v string) *GetHotspotTrackingResponseBodyData {
	s.PodScope = &v
	return s
}

func (s *GetHotspotTrackingResponseBodyData) SetSeries(v *GetHotspotTrackingResponseBodyDataSeries) *GetHotspotTrackingResponseBodyData {
	s.Series = v
	return s
}

func (s *GetHotspotTrackingResponseBodyData) SetTable(v string) *GetHotspotTrackingResponseBodyData {
	s.Table = &v
	return s
}

func (s *GetHotspotTrackingResponseBodyData) Validate() error {
	if s.Flame != nil {
		if err := s.Flame.Validate(); err != nil {
			return err
		}
	}
	if s.Series != nil {
		if err := s.Series.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetHotspotTrackingResponseBodyDataFlame struct {
	// The list of column names.
	Columns []*string `json:"columns,omitempty" xml:"columns,omitempty" type:"Repeated"`
	// The list of flame graph data.
	Values [][]*string `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s GetHotspotTrackingResponseBodyDataFlame) String() string {
	return dara.Prettify(s)
}

func (s GetHotspotTrackingResponseBodyDataFlame) GoString() string {
	return s.String()
}

func (s *GetHotspotTrackingResponseBodyDataFlame) GetColumns() []*string {
	return s.Columns
}

func (s *GetHotspotTrackingResponseBodyDataFlame) GetValues() [][]*string {
	return s.Values
}

func (s *GetHotspotTrackingResponseBodyDataFlame) SetColumns(v []*string) *GetHotspotTrackingResponseBodyDataFlame {
	s.Columns = v
	return s
}

func (s *GetHotspotTrackingResponseBodyDataFlame) SetValues(v [][]*string) *GetHotspotTrackingResponseBodyDataFlame {
	s.Values = v
	return s
}

func (s *GetHotspotTrackingResponseBodyDataFlame) Validate() error {
	return dara.Validate(s)
}

type GetHotspotTrackingResponseBodyDataSeries struct {
	// The list of column names.
	Columns []*string `json:"columns,omitempty" xml:"columns,omitempty" type:"Repeated"`
	// The list of hot spot time series data.
	Values [][]*string `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s GetHotspotTrackingResponseBodyDataSeries) String() string {
	return dara.Prettify(s)
}

func (s GetHotspotTrackingResponseBodyDataSeries) GoString() string {
	return s.String()
}

func (s *GetHotspotTrackingResponseBodyDataSeries) GetColumns() []*string {
	return s.Columns
}

func (s *GetHotspotTrackingResponseBodyDataSeries) GetValues() [][]*string {
	return s.Values
}

func (s *GetHotspotTrackingResponseBodyDataSeries) SetColumns(v []*string) *GetHotspotTrackingResponseBodyDataSeries {
	s.Columns = v
	return s
}

func (s *GetHotspotTrackingResponseBodyDataSeries) SetValues(v [][]*string) *GetHotspotTrackingResponseBodyDataSeries {
	s.Values = v
	return s
}

func (s *GetHotspotTrackingResponseBodyDataSeries) Validate() error {
	return dara.Validate(s)
}

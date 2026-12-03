// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMmsNetworkBandwidthResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetMmsNetworkBandwidthResponseBodyData) *GetMmsNetworkBandwidthResponseBody
	GetData() *GetMmsNetworkBandwidthResponseBodyData
	SetRequestId(v string) *GetMmsNetworkBandwidthResponseBody
	GetRequestId() *string
}

type GetMmsNetworkBandwidthResponseBody struct {
	// The NetworkLink bandwidth query results.
	Data *GetMmsNetworkBandwidthResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetMmsNetworkBandwidthResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMmsNetworkBandwidthResponseBody) GoString() string {
	return s.String()
}

func (s *GetMmsNetworkBandwidthResponseBody) GetData() *GetMmsNetworkBandwidthResponseBodyData {
	return s.Data
}

func (s *GetMmsNetworkBandwidthResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMmsNetworkBandwidthResponseBody) SetData(v *GetMmsNetworkBandwidthResponseBodyData) *GetMmsNetworkBandwidthResponseBody {
	s.Data = v
	return s
}

func (s *GetMmsNetworkBandwidthResponseBody) SetRequestId(v string) *GetMmsNetworkBandwidthResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMmsNetworkBandwidthResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMmsNetworkBandwidthResponseBodyData struct {
	// The per-minute inbound and outbound bandwidth details.
	Detail []*GetMmsNetworkBandwidthResponseBodyDataDetail `json:"detail,omitempty" xml:"detail,omitempty" type:"Repeated"`
	// The average inbound bandwidth within the query range, in bit/s.
	//
	// example:
	//
	// 2000000
	InAvg *string `json:"inAvg,omitempty" xml:"inAvg,omitempty"`
	// The effective maximum bandwidth of the NetworkLink, in bit/s. This field may not be returned when the upstream maximum bandwidth query is unavailable.
	//
	// example:
	//
	// 1000000000
	MaxBandwidth *float64 `json:"maxBandwidth,omitempty" xml:"maxBandwidth,omitempty"`
	// The queried NetworkLink.
	//
	// example:
	//
	// vpc-uf6k8qhqykigh8xv1qbe8:cn-shanghai
	Networklink *string `json:"networklink,omitempty" xml:"networklink,omitempty"`
	// The average outbound bandwidth within the query range, in bit/s.
	//
	// example:
	//
	// 1000000
	OutAvg *string `json:"outAvg,omitempty" xml:"outAvg,omitempty"`
}

func (s GetMmsNetworkBandwidthResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMmsNetworkBandwidthResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMmsNetworkBandwidthResponseBodyData) GetDetail() []*GetMmsNetworkBandwidthResponseBodyDataDetail {
	return s.Detail
}

func (s *GetMmsNetworkBandwidthResponseBodyData) GetInAvg() *string {
	return s.InAvg
}

func (s *GetMmsNetworkBandwidthResponseBodyData) GetMaxBandwidth() *float64 {
	return s.MaxBandwidth
}

func (s *GetMmsNetworkBandwidthResponseBodyData) GetNetworklink() *string {
	return s.Networklink
}

func (s *GetMmsNetworkBandwidthResponseBodyData) GetOutAvg() *string {
	return s.OutAvg
}

func (s *GetMmsNetworkBandwidthResponseBodyData) SetDetail(v []*GetMmsNetworkBandwidthResponseBodyDataDetail) *GetMmsNetworkBandwidthResponseBodyData {
	s.Detail = v
	return s
}

func (s *GetMmsNetworkBandwidthResponseBodyData) SetInAvg(v string) *GetMmsNetworkBandwidthResponseBodyData {
	s.InAvg = &v
	return s
}

func (s *GetMmsNetworkBandwidthResponseBodyData) SetMaxBandwidth(v float64) *GetMmsNetworkBandwidthResponseBodyData {
	s.MaxBandwidth = &v
	return s
}

func (s *GetMmsNetworkBandwidthResponseBodyData) SetNetworklink(v string) *GetMmsNetworkBandwidthResponseBodyData {
	s.Networklink = &v
	return s
}

func (s *GetMmsNetworkBandwidthResponseBodyData) SetOutAvg(v string) *GetMmsNetworkBandwidthResponseBodyData {
	s.OutAvg = &v
	return s
}

func (s *GetMmsNetworkBandwidthResponseBodyData) Validate() error {
	if s.Detail != nil {
		for _, item := range s.Detail {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetMmsNetworkBandwidthResponseBodyDataDetail struct {
	// The inbound bandwidth, in bit/s.
	//
	// example:
	//
	// 2000000
	In *float64 `json:"in,omitempty" xml:"in,omitempty"`
	// The outbound bandwidth, in bit/s.
	//
	// example:
	//
	// 1000000
	Out *float64 `json:"out,omitempty" xml:"out,omitempty"`
	// The timestamp of the data point, specified as a UNIX timestamp in seconds. Adjacent data points are 60 seconds apart.
	//
	// example:
	//
	// 1744272600
	Time *int64 `json:"time,omitempty" xml:"time,omitempty"`
}

func (s GetMmsNetworkBandwidthResponseBodyDataDetail) String() string {
	return dara.Prettify(s)
}

func (s GetMmsNetworkBandwidthResponseBodyDataDetail) GoString() string {
	return s.String()
}

func (s *GetMmsNetworkBandwidthResponseBodyDataDetail) GetIn() *float64 {
	return s.In
}

func (s *GetMmsNetworkBandwidthResponseBodyDataDetail) GetOut() *float64 {
	return s.Out
}

func (s *GetMmsNetworkBandwidthResponseBodyDataDetail) GetTime() *int64 {
	return s.Time
}

func (s *GetMmsNetworkBandwidthResponseBodyDataDetail) SetIn(v float64) *GetMmsNetworkBandwidthResponseBodyDataDetail {
	s.In = &v
	return s
}

func (s *GetMmsNetworkBandwidthResponseBodyDataDetail) SetOut(v float64) *GetMmsNetworkBandwidthResponseBodyDataDetail {
	s.Out = &v
	return s
}

func (s *GetMmsNetworkBandwidthResponseBodyDataDetail) SetTime(v int64) *GetMmsNetworkBandwidthResponseBodyDataDetail {
	s.Time = &v
	return s
}

func (s *GetMmsNetworkBandwidthResponseBodyDataDetail) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDataFilter interface {
	dara.Model
	String() string
	GoString() string
	SetMaxRecords(v int32) *DataFilter
	GetMaxRecords() *int32
	SetProvided(v map[string]interface{}) *DataFilter
	GetProvided() map[string]interface{}
	SetQuery(v string) *DataFilter
	GetQuery() *string
	SetSamplingRate(v int32) *DataFilter
	GetSamplingRate() *int32
	SetServiceNames(v []*string) *DataFilter
	GetServiceNames() []*string
}

type DataFilter struct {
	MaxRecords   *int32                 `json:"maxRecords,omitempty" xml:"maxRecords,omitempty"`
	Provided     map[string]interface{} `json:"provided,omitempty" xml:"provided,omitempty"`
	Query        *string                `json:"query,omitempty" xml:"query,omitempty"`
	SamplingRate *int32                 `json:"samplingRate,omitempty" xml:"samplingRate,omitempty"`
	ServiceNames []*string              `json:"serviceNames,omitempty" xml:"serviceNames,omitempty" type:"Repeated"`
}

func (s DataFilter) String() string {
	return dara.Prettify(s)
}

func (s DataFilter) GoString() string {
	return s.String()
}

func (s *DataFilter) GetMaxRecords() *int32 {
	return s.MaxRecords
}

func (s *DataFilter) GetProvided() map[string]interface{} {
	return s.Provided
}

func (s *DataFilter) GetQuery() *string {
	return s.Query
}

func (s *DataFilter) GetSamplingRate() *int32 {
	return s.SamplingRate
}

func (s *DataFilter) GetServiceNames() []*string {
	return s.ServiceNames
}

func (s *DataFilter) SetMaxRecords(v int32) *DataFilter {
	s.MaxRecords = &v
	return s
}

func (s *DataFilter) SetProvided(v map[string]interface{}) *DataFilter {
	s.Provided = v
	return s
}

func (s *DataFilter) SetQuery(v string) *DataFilter {
	s.Query = &v
	return s
}

func (s *DataFilter) SetSamplingRate(v int32) *DataFilter {
	s.SamplingRate = &v
	return s
}

func (s *DataFilter) SetServiceNames(v []*string) *DataFilter {
	s.ServiceNames = v
	return s
}

func (s *DataFilter) Validate() error {
	return dara.Validate(s)
}

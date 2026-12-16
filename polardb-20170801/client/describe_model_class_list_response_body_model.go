// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeModelClassListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetItems(v []*DescribeModelClassListResponseBodyItems) *DescribeModelClassListResponseBody
	GetItems() []*DescribeModelClassListResponseBodyItems
	SetRegionId(v string) *DescribeModelClassListResponseBody
	GetRegionId() *string
	SetRequestId(v string) *DescribeModelClassListResponseBody
	GetRequestId() *string
}

type DescribeModelClassListResponseBody struct {
	// The list of available model specifications.
	Items []*DescribeModelClassListResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The ID of the queried region.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// E2E-REQUEST-ID
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeModelClassListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeModelClassListResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeModelClassListResponseBody) GetItems() []*DescribeModelClassListResponseBodyItems {
	return s.Items
}

func (s *DescribeModelClassListResponseBody) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeModelClassListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeModelClassListResponseBody) SetItems(v []*DescribeModelClassListResponseBodyItems) *DescribeModelClassListResponseBody {
	s.Items = v
	return s
}

func (s *DescribeModelClassListResponseBody) SetRegionId(v string) *DescribeModelClassListResponseBody {
	s.RegionId = &v
	return s
}

func (s *DescribeModelClassListResponseBody) SetRequestId(v string) *DescribeModelClassListResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeModelClassListResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeModelClassListResponseBodyItems struct {
	// The code of the model deployment specification.
	//
	// example:
	//
	// polar.pg.g8.2xlarge.gu2050
	ClassCode *string `json:"ClassCode,omitempty" xml:"ClassCode,omitempty"`
	// The number of CPU cores for the specification.
	//
	// example:
	//
	// 8
	Cpu *int32 `json:"Cpu,omitempty" xml:"Cpu,omitempty"`
	// The default model capacity of the specification.
	//
	// example:
	//
	// 1000
	DefaultCapacity *int64 `json:"DefaultCapacity,omitempty" xml:"DefaultCapacity,omitempty"`
	// The default inference engine used for the specification.
	//
	// example:
	//
	// sglang
	DefaultEngine *string `json:"DefaultEngine,omitempty" xml:"DefaultEngine,omitempty"`
	// The startup configurations indexed by inference engine name.
	EngineConfigs map[string]*ItemsEngineConfigsValue `json:"EngineConfigs,omitempty" xml:"EngineConfigs,omitempty"`
	// The hourly price converted by dividing the discounted monthly subscription price by 720, in CNY. This parameter is an empty string if the price inquiry is unavailable.
	//
	// example:
	//
	// 28.75
	HourlyConvertedPrice *string `json:"HourlyConvertedPrice,omitempty" xml:"HourlyConvertedPrice,omitempty"`
	// The memory size of the specification, in GB.
	//
	// example:
	//
	// 32
	MemoryClass *int32 `json:"MemoryClass,omitempty" xml:"MemoryClass,omitempty"`
	// The discounted monthly subscription price of the specification for the customer, in CNY. This parameter is an empty string if the price inquiry is unavailable.
	//
	// example:
	//
	// 20700.00
	MonthlyDiscountPrice *string `json:"MonthlyDiscountPrice,omitempty" xml:"MonthlyDiscountPrice,omitempty"`
	// The original monthly subscription price of the specification, in CNY. This parameter is an empty string if the price inquiry is unavailable.
	//
	// example:
	//
	// 20700.00
	MonthlyOriginalPrice *string `json:"MonthlyOriginalPrice,omitempty" xml:"MonthlyOriginalPrice,omitempty"`
	// The list of inference engines supported by the specification.
	SupportedEngines []*string `json:"SupportedEngines,omitempty" xml:"SupportedEngines,omitempty" type:"Repeated"`
}

func (s DescribeModelClassListResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s DescribeModelClassListResponseBodyItems) GoString() string {
	return s.String()
}

func (s *DescribeModelClassListResponseBodyItems) GetClassCode() *string {
	return s.ClassCode
}

func (s *DescribeModelClassListResponseBodyItems) GetCpu() *int32 {
	return s.Cpu
}

func (s *DescribeModelClassListResponseBodyItems) GetDefaultCapacity() *int64 {
	return s.DefaultCapacity
}

func (s *DescribeModelClassListResponseBodyItems) GetDefaultEngine() *string {
	return s.DefaultEngine
}

func (s *DescribeModelClassListResponseBodyItems) GetEngineConfigs() map[string]*ItemsEngineConfigsValue {
	return s.EngineConfigs
}

func (s *DescribeModelClassListResponseBodyItems) GetHourlyConvertedPrice() *string {
	return s.HourlyConvertedPrice
}

func (s *DescribeModelClassListResponseBodyItems) GetMemoryClass() *int32 {
	return s.MemoryClass
}

func (s *DescribeModelClassListResponseBodyItems) GetMonthlyDiscountPrice() *string {
	return s.MonthlyDiscountPrice
}

func (s *DescribeModelClassListResponseBodyItems) GetMonthlyOriginalPrice() *string {
	return s.MonthlyOriginalPrice
}

func (s *DescribeModelClassListResponseBodyItems) GetSupportedEngines() []*string {
	return s.SupportedEngines
}

func (s *DescribeModelClassListResponseBodyItems) SetClassCode(v string) *DescribeModelClassListResponseBodyItems {
	s.ClassCode = &v
	return s
}

func (s *DescribeModelClassListResponseBodyItems) SetCpu(v int32) *DescribeModelClassListResponseBodyItems {
	s.Cpu = &v
	return s
}

func (s *DescribeModelClassListResponseBodyItems) SetDefaultCapacity(v int64) *DescribeModelClassListResponseBodyItems {
	s.DefaultCapacity = &v
	return s
}

func (s *DescribeModelClassListResponseBodyItems) SetDefaultEngine(v string) *DescribeModelClassListResponseBodyItems {
	s.DefaultEngine = &v
	return s
}

func (s *DescribeModelClassListResponseBodyItems) SetEngineConfigs(v map[string]*ItemsEngineConfigsValue) *DescribeModelClassListResponseBodyItems {
	s.EngineConfigs = v
	return s
}

func (s *DescribeModelClassListResponseBodyItems) SetHourlyConvertedPrice(v string) *DescribeModelClassListResponseBodyItems {
	s.HourlyConvertedPrice = &v
	return s
}

func (s *DescribeModelClassListResponseBodyItems) SetMemoryClass(v int32) *DescribeModelClassListResponseBodyItems {
	s.MemoryClass = &v
	return s
}

func (s *DescribeModelClassListResponseBodyItems) SetMonthlyDiscountPrice(v string) *DescribeModelClassListResponseBodyItems {
	s.MonthlyDiscountPrice = &v
	return s
}

func (s *DescribeModelClassListResponseBodyItems) SetMonthlyOriginalPrice(v string) *DescribeModelClassListResponseBodyItems {
	s.MonthlyOriginalPrice = &v
	return s
}

func (s *DescribeModelClassListResponseBodyItems) SetSupportedEngines(v []*string) *DescribeModelClassListResponseBodyItems {
	s.SupportedEngines = v
	return s
}

func (s *DescribeModelClassListResponseBodyItems) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListQuotasResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetQuotas(v []*ListQuotasResponseBodyQuotas) *ListQuotasResponseBody
	GetQuotas() []*ListQuotasResponseBodyQuotas
	SetRequestId(v string) *ListQuotasResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *ListQuotasResponseBody
	GetTotalCount() *int64
}

type ListQuotasResponseBody struct {
	// The list of resource quotas.
	Quotas []*ListQuotasResponseBodyQuotas `json:"Quotas,omitempty" xml:"Quotas,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The number of resource quotas that meet the filter conditions.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListQuotasResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListQuotasResponseBody) GoString() string {
	return s.String()
}

func (s *ListQuotasResponseBody) GetQuotas() []*ListQuotasResponseBodyQuotas {
	return s.Quotas
}

func (s *ListQuotasResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListQuotasResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListQuotasResponseBody) SetQuotas(v []*ListQuotasResponseBodyQuotas) *ListQuotasResponseBody {
	s.Quotas = v
	return s
}

func (s *ListQuotasResponseBody) SetRequestId(v string) *ListQuotasResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListQuotasResponseBody) SetTotalCount(v int64) *ListQuotasResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListQuotasResponseBody) Validate() error {
	if s.Quotas != nil {
		for _, item := range s.Quotas {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListQuotasResponseBodyQuotas struct {
	// The alias of the resource quota.
	//
	// example:
	//
	// Default quota
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The ID of the quota.
	//
	// example:
	//
	// 1828233
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The billing mode. Valid values:
	//
	// - isolate: subscription.
	//
	// - share: pay-as-you-go.
	//
	// example:
	//
	// isolate
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The name of the quota.
	//
	// example:
	//
	// quota-name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The product name. Valid values:
	//
	// - PAI_isolate: PAI subscription resource group (PAI CPU).
	//
	// - PAI_share: PAI pay-as-you-go resource group (PAI GPU).
	//
	// example:
	//
	// PAI_share
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The type of the resource quota. Valid values:
	//
	// - PAI: MaxCompute GPU resource group clusters.
	//
	// example:
	//
	// PAI
	QuotaType *string `json:"QuotaType,omitempty" xml:"QuotaType,omitempty"`
	// The list of specification descriptions.
	//
	// example:
	//
	// {\"cu\":\"11500\",\"minCu\":\"2300\",\"parentId\":\"0\"}
	Specs []*ListQuotasResponseBodyQuotasSpecs `json:"Specs,omitempty" xml:"Specs,omitempty" type:"Repeated"`
}

func (s ListQuotasResponseBodyQuotas) String() string {
	return dara.Prettify(s)
}

func (s ListQuotasResponseBodyQuotas) GoString() string {
	return s.String()
}

func (s *ListQuotasResponseBodyQuotas) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListQuotasResponseBodyQuotas) GetId() *string {
	return s.Id
}

func (s *ListQuotasResponseBodyQuotas) GetMode() *string {
	return s.Mode
}

func (s *ListQuotasResponseBodyQuotas) GetName() *string {
	return s.Name
}

func (s *ListQuotasResponseBodyQuotas) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListQuotasResponseBodyQuotas) GetQuotaType() *string {
	return s.QuotaType
}

func (s *ListQuotasResponseBodyQuotas) GetSpecs() []*ListQuotasResponseBodyQuotasSpecs {
	return s.Specs
}

func (s *ListQuotasResponseBodyQuotas) SetDisplayName(v string) *ListQuotasResponseBodyQuotas {
	s.DisplayName = &v
	return s
}

func (s *ListQuotasResponseBodyQuotas) SetId(v string) *ListQuotasResponseBodyQuotas {
	s.Id = &v
	return s
}

func (s *ListQuotasResponseBodyQuotas) SetMode(v string) *ListQuotasResponseBodyQuotas {
	s.Mode = &v
	return s
}

func (s *ListQuotasResponseBodyQuotas) SetName(v string) *ListQuotasResponseBodyQuotas {
	s.Name = &v
	return s
}

func (s *ListQuotasResponseBodyQuotas) SetProductCode(v string) *ListQuotasResponseBodyQuotas {
	s.ProductCode = &v
	return s
}

func (s *ListQuotasResponseBodyQuotas) SetQuotaType(v string) *ListQuotasResponseBodyQuotas {
	s.QuotaType = &v
	return s
}

func (s *ListQuotasResponseBodyQuotas) SetSpecs(v []*ListQuotasResponseBodyQuotasSpecs) *ListQuotasResponseBodyQuotas {
	s.Specs = v
	return s
}

func (s *ListQuotasResponseBodyQuotas) Validate() error {
	if s.Specs != nil {
		for _, item := range s.Specs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListQuotasResponseBodyQuotasSpecs struct {
	// The name of the specification.
	//
	// example:
	//
	// cu
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The type. This field can be empty.
	//
	// example:
	//
	// string
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The value of the specification.
	//
	// example:
	//
	// 11500
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListQuotasResponseBodyQuotasSpecs) String() string {
	return dara.Prettify(s)
}

func (s ListQuotasResponseBodyQuotasSpecs) GoString() string {
	return s.String()
}

func (s *ListQuotasResponseBodyQuotasSpecs) GetName() *string {
	return s.Name
}

func (s *ListQuotasResponseBodyQuotasSpecs) GetType() *string {
	return s.Type
}

func (s *ListQuotasResponseBodyQuotasSpecs) GetValue() *string {
	return s.Value
}

func (s *ListQuotasResponseBodyQuotasSpecs) SetName(v string) *ListQuotasResponseBodyQuotasSpecs {
	s.Name = &v
	return s
}

func (s *ListQuotasResponseBodyQuotasSpecs) SetType(v string) *ListQuotasResponseBodyQuotasSpecs {
	s.Type = &v
	return s
}

func (s *ListQuotasResponseBodyQuotasSpecs) SetValue(v string) *ListQuotasResponseBodyQuotasSpecs {
	s.Value = &v
	return s
}

func (s *ListQuotasResponseBodyQuotasSpecs) Validate() error {
	return dara.Validate(s)
}

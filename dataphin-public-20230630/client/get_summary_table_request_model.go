// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSummaryTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizUnitId(v int64) *GetSummaryTableRequest
	GetBizUnitId() *int64
	SetEnv(v string) *GetSummaryTableRequest
	GetEnv() *string
	SetModelId(v int64) *GetSummaryTableRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *GetSummaryTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetSummaryTableRequest
	GetOpUserId() *string
}

type GetSummaryTableRequest struct {
	// Required. The business unit ID. Use the BizUnitId from the same row as the ModelId returned by ListSummaryTables.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// Optional. Default value: PROD. In Basic mode, only PROD (production environment) is supported. In Standard mode, you can select DEV (development environment) or PROD (production environment). Use the same environment for list and detail queries.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// Required. The model ID. Use the ModelId from ListSummaryTables to specify the target aggregate table. Do not pass a derived metric ID or a statistical granularity ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223553
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operator user ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
}

func (s GetSummaryTableRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSummaryTableRequest) GoString() string {
	return s.String()
}

func (s *GetSummaryTableRequest) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *GetSummaryTableRequest) GetEnv() *string {
	return s.Env
}

func (s *GetSummaryTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetSummaryTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetSummaryTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetSummaryTableRequest) SetBizUnitId(v int64) *GetSummaryTableRequest {
	s.BizUnitId = &v
	return s
}

func (s *GetSummaryTableRequest) SetEnv(v string) *GetSummaryTableRequest {
	s.Env = &v
	return s
}

func (s *GetSummaryTableRequest) SetModelId(v int64) *GetSummaryTableRequest {
	s.ModelId = &v
	return s
}

func (s *GetSummaryTableRequest) SetOpTenantId(v int64) *GetSummaryTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetSummaryTableRequest) SetOpUserId(v string) *GetSummaryTableRequest {
	s.OpUserId = &v
	return s
}

func (s *GetSummaryTableRequest) Validate() error {
	return dara.Validate(s)
}

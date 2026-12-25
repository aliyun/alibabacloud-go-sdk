// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOpaStrategyDetailNewRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetOpaStrategyDetailNewRequest
	GetResourceDirectoryAccountId() *int64
	SetStrategyId(v int64) *GetOpaStrategyDetailNewRequest
	GetStrategyId() *int64
}

type GetOpaStrategyDetailNewRequest struct {
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The policy ID.
	//
	// >You can call the [ListOpaClusterStrategyNew](https://help.aliyun.com/document_detail/2623574.html) operation to obtain the value of this parameter.
	//
	// This parameter is required. If it is not provided, the API returns an HTTP 400 error with the error code -101.
	//
	// example:
	//
	// 1349
	StrategyId *int64 `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s GetOpaStrategyDetailNewRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOpaStrategyDetailNewRequest) GoString() string {
	return s.String()
}

func (s *GetOpaStrategyDetailNewRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetOpaStrategyDetailNewRequest) GetStrategyId() *int64 {
	return s.StrategyId
}

func (s *GetOpaStrategyDetailNewRequest) SetResourceDirectoryAccountId(v int64) *GetOpaStrategyDetailNewRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetOpaStrategyDetailNewRequest) SetStrategyId(v int64) *GetOpaStrategyDetailNewRequest {
	s.StrategyId = &v
	return s
}

func (s *GetOpaStrategyDetailNewRequest) Validate() error {
	return dara.Validate(s)
}

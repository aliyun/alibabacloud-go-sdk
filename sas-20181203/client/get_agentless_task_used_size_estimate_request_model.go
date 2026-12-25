// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentlessTaskUsedSizeEstimateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetSelectionType(v string) *GetAgentlessTaskUsedSizeEstimateRequest
	GetAssetSelectionType() *string
	SetResourceDirectoryAccountId(v int64) *GetAgentlessTaskUsedSizeEstimateRequest
	GetResourceDirectoryAccountId() *int64
}

type GetAgentlessTaskUsedSizeEstimateRequest struct {
	// The asset selection identifier.
	//
	// This parameter is required.
	//
	// example:
	//
	// AGENTLESS_SCAN_ONCE_TASK_1720145******
	AssetSelectionType *string `json:"AssetSelectionType,omitempty" xml:"AssetSelectionType,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetAgentlessTaskUsedSizeEstimateRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAgentlessTaskUsedSizeEstimateRequest) GoString() string {
	return s.String()
}

func (s *GetAgentlessTaskUsedSizeEstimateRequest) GetAssetSelectionType() *string {
	return s.AssetSelectionType
}

func (s *GetAgentlessTaskUsedSizeEstimateRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAgentlessTaskUsedSizeEstimateRequest) SetAssetSelectionType(v string) *GetAgentlessTaskUsedSizeEstimateRequest {
	s.AssetSelectionType = &v
	return s
}

func (s *GetAgentlessTaskUsedSizeEstimateRequest) SetResourceDirectoryAccountId(v int64) *GetAgentlessTaskUsedSizeEstimateRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAgentlessTaskUsedSizeEstimateRequest) Validate() error {
	return dara.Validate(s)
}

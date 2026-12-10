// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetNetworkReachableAnalysisRequest interface {
	dara.Model
	String() string
	GoString() string
	SetNetworkReachableAnalysisId(v string) *GetNetworkReachableAnalysisRequest
	GetNetworkReachableAnalysisId() *string
	SetRegionId(v string) *GetNetworkReachableAnalysisRequest
	GetRegionId() *string
}

type GetNetworkReachableAnalysisRequest struct {
	// The ID of the network reachability analysis task. You can obtain the network reachability analysis ID by calling the **CreateNetworkRearchableAnalysis*	- operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// nra-90eef36a9e6e4662****
	NetworkReachableAnalysisId *string `json:"NetworkReachableAnalysisId,omitempty" xml:"NetworkReachableAnalysisId,omitempty"`
	// The region ID of the network reachability analysis task.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s GetNetworkReachableAnalysisRequest) String() string {
	return dara.Prettify(s)
}

func (s GetNetworkReachableAnalysisRequest) GoString() string {
	return s.String()
}

func (s *GetNetworkReachableAnalysisRequest) GetNetworkReachableAnalysisId() *string {
	return s.NetworkReachableAnalysisId
}

func (s *GetNetworkReachableAnalysisRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetNetworkReachableAnalysisRequest) SetNetworkReachableAnalysisId(v string) *GetNetworkReachableAnalysisRequest {
	s.NetworkReachableAnalysisId = &v
	return s
}

func (s *GetNetworkReachableAnalysisRequest) SetRegionId(v string) *GetNetworkReachableAnalysisRequest {
	s.RegionId = &v
	return s
}

func (s *GetNetworkReachableAnalysisRequest) Validate() error {
	return dara.Validate(s)
}

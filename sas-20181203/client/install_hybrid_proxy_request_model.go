// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInstallHybridProxyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterName(v string) *InstallHybridProxyRequest
	GetClusterName() *string
	SetInstallCode(v string) *InstallHybridProxyRequest
	GetInstallCode() *string
	SetResourceDirectoryAccountId(v int64) *InstallHybridProxyRequest
	GetResourceDirectoryAccountId() *int64
	SetYundunUuids(v []*string) *InstallHybridProxyRequest
	GetYundunUuids() []*string
}

type InstallHybridProxyRequest struct {
	// The name of the cluster.
	//
	// This parameter is required. If it is not provided, the service returns HTTP 400 with the error message Illegal parameter.
	//
	// example:
	//
	// proxy-test
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The client installation code.
	//
	// This parameter is required. If it is not provided, the service returns HTTP 400 with the error message Illegal parameter.
	//
	// example:
	//
	// Z9c8SA
	InstallCode                *string `json:"InstallCode,omitempty" xml:"InstallCode,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of UUIDs for the proxy machines.
	//
	// This parameter is required. If it is not provided, the service returns HTTP 400 with the error message Illegal parameter.
	YundunUuids []*string `json:"YundunUuids,omitempty" xml:"YundunUuids,omitempty" type:"Repeated"`
}

func (s InstallHybridProxyRequest) String() string {
	return dara.Prettify(s)
}

func (s InstallHybridProxyRequest) GoString() string {
	return s.String()
}

func (s *InstallHybridProxyRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *InstallHybridProxyRequest) GetInstallCode() *string {
	return s.InstallCode
}

func (s *InstallHybridProxyRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *InstallHybridProxyRequest) GetYundunUuids() []*string {
	return s.YundunUuids
}

func (s *InstallHybridProxyRequest) SetClusterName(v string) *InstallHybridProxyRequest {
	s.ClusterName = &v
	return s
}

func (s *InstallHybridProxyRequest) SetInstallCode(v string) *InstallHybridProxyRequest {
	s.InstallCode = &v
	return s
}

func (s *InstallHybridProxyRequest) SetResourceDirectoryAccountId(v int64) *InstallHybridProxyRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *InstallHybridProxyRequest) SetYundunUuids(v []*string) *InstallHybridProxyRequest {
	s.YundunUuids = v
	return s
}

func (s *InstallHybridProxyRequest) Validate() error {
	return dara.Validate(s)
}

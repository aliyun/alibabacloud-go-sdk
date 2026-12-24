// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeHybridProxyPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterName(v string) *DescribeHybridProxyPolicyRequest
	GetClusterName() *string
	SetResourceDirectoryAccountId(v int64) *DescribeHybridProxyPolicyRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeHybridProxyPolicyRequest struct {
	// The name of the proxy cluster. You can view the cluster name in the console.
	//
	// This parameter is required.
	//
	// example:
	//
	// test-idc
	ClusterName                *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeHybridProxyPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeHybridProxyPolicyRequest) GoString() string {
	return s.String()
}

func (s *DescribeHybridProxyPolicyRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *DescribeHybridProxyPolicyRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeHybridProxyPolicyRequest) SetClusterName(v string) *DescribeHybridProxyPolicyRequest {
	s.ClusterName = &v
	return s
}

func (s *DescribeHybridProxyPolicyRequest) SetResourceDirectoryAccountId(v int64) *DescribeHybridProxyPolicyRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeHybridProxyPolicyRequest) Validate() error {
	return dara.Validate(s)
}

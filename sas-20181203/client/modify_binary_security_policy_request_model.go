// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyBinarySecurityPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusters(v string) *ModifyBinarySecurityPolicyRequest
	GetClusters() *string
	SetName(v string) *ModifyBinarySecurityPolicyRequest
	GetName() *string
	SetPolicy(v string) *ModifyBinarySecurityPolicyRequest
	GetPolicy() *string
	SetRemark(v string) *ModifyBinarySecurityPolicyRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *ModifyBinarySecurityPolicyRequest
	GetResourceDirectoryAccountId() *int64
	SetResourceOwnerId(v int64) *ModifyBinarySecurityPolicyRequest
	GetResourceOwnerId() *int64
	SetSourceIp(v string) *ModifyBinarySecurityPolicyRequest
	GetSourceIp() *string
	SetStatus(v string) *ModifyBinarySecurityPolicyRequest
	GetStatus() *string
}

type ModifyBinarySecurityPolicyRequest struct {
	// The cluster information.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{\"Namespaces\":[\"default\"],\"ClusterId\":\"c9f5b93a8da8f4341b77***********\"},{\"Namespaces\":[\"default\"],\"ClusterId\":\"cc12429dbb8f644f690b0***********\"}]
	Clusters *string `json:"Clusters,omitempty" xml:"Clusters,omitempty"`
	// The policy name.
	//
	// This parameter is required. If this parameter is not specified, the service returns InvalidParam (HTTP 400).
	//
	// example:
	//
	// test-policy-04-11
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The policy content in JSON format. Valid keys:
	//
	// - **policyMode**: the policy type. Default value: requireAttestor.
	//
	// - **requiredAttestors**: the required attestors.
	//
	// This parameter is required.
	//
	// example:
	//
	// {\"PolicyMode\":\"requireAttestor\",\"RequiredAttestors\":[\"test-xcs-04-11-****\"]}
	Policy *string `json:"Policy,omitempty" xml:"Policy,omitempty"`
	// The remark.
	//
	// This parameter is required. If this parameter is not specified, the service returns InvalidParam (HTTP 400).
	//
	// example:
	//
	// Remark
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	ResourceOwnerId            *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 115.213.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// Settings to enable or disable the policy. Valid values:
	//
	// - **enabled**: enables the mitigation policies.
	//
	// - **disabled**: disables the mitigation policies.
	//
	// This parameter is required. If this parameter is not specified, the service returns InvalidParam (HTTP 400).
	//
	// example:
	//
	// enabled
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ModifyBinarySecurityPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyBinarySecurityPolicyRequest) GoString() string {
	return s.String()
}

func (s *ModifyBinarySecurityPolicyRequest) GetClusters() *string {
	return s.Clusters
}

func (s *ModifyBinarySecurityPolicyRequest) GetName() *string {
	return s.Name
}

func (s *ModifyBinarySecurityPolicyRequest) GetPolicy() *string {
	return s.Policy
}

func (s *ModifyBinarySecurityPolicyRequest) GetRemark() *string {
	return s.Remark
}

func (s *ModifyBinarySecurityPolicyRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyBinarySecurityPolicyRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyBinarySecurityPolicyRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *ModifyBinarySecurityPolicyRequest) GetStatus() *string {
	return s.Status
}

func (s *ModifyBinarySecurityPolicyRequest) SetClusters(v string) *ModifyBinarySecurityPolicyRequest {
	s.Clusters = &v
	return s
}

func (s *ModifyBinarySecurityPolicyRequest) SetName(v string) *ModifyBinarySecurityPolicyRequest {
	s.Name = &v
	return s
}

func (s *ModifyBinarySecurityPolicyRequest) SetPolicy(v string) *ModifyBinarySecurityPolicyRequest {
	s.Policy = &v
	return s
}

func (s *ModifyBinarySecurityPolicyRequest) SetRemark(v string) *ModifyBinarySecurityPolicyRequest {
	s.Remark = &v
	return s
}

func (s *ModifyBinarySecurityPolicyRequest) SetResourceDirectoryAccountId(v int64) *ModifyBinarySecurityPolicyRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyBinarySecurityPolicyRequest) SetResourceOwnerId(v int64) *ModifyBinarySecurityPolicyRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyBinarySecurityPolicyRequest) SetSourceIp(v string) *ModifyBinarySecurityPolicyRequest {
	s.SourceIp = &v
	return s
}

func (s *ModifyBinarySecurityPolicyRequest) SetStatus(v string) *ModifyBinarySecurityPolicyRequest {
	s.Status = &v
	return s
}

func (s *ModifyBinarySecurityPolicyRequest) Validate() error {
	return dara.Validate(s)
}

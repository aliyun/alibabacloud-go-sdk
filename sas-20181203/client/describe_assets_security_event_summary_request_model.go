// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAssetsSecurityEventSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *DescribeAssetsSecurityEventSummaryRequest
	GetClusterId() *string
	SetContainerFieldName(v string) *DescribeAssetsSecurityEventSummaryRequest
	GetContainerFieldName() *string
	SetContainerFieldValue(v string) *DescribeAssetsSecurityEventSummaryRequest
	GetContainerFieldValue() *string
	SetResourceDirectoryAccountId(v int64) *DescribeAssetsSecurityEventSummaryRequest
	GetResourceDirectoryAccountId() *int64
	SetResourceOwnerId(v int64) *DescribeAssetsSecurityEventSummaryRequest
	GetResourceOwnerId() *int64
	SetSourceIp(v string) *DescribeAssetsSecurityEventSummaryRequest
	GetSourceIp() *string
}

type DescribeAssetsSecurityEventSummaryRequest struct {
	// The ID of the container cluster to query.
	//
	// > You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to obtain this parameter.
	//
	// example:
	//
	// cc58f827d893f4d7fb3e34b5d4395****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The container search field. Valid values:
	//
	// - **instanceId**: the container instance ID
	//
	// - **clusterId**: the cluster ID
	//
	// - **regionId**: the container region
	//
	// - **clusterName**: the cluster name
	//
	// - **image**: the image name
	//
	// - **imageRepoName**: the image repository name
	//
	// - **imageRepoNamespace**: the image repository namespace
	//
	// - **imageRepoTag**: the image repository tag
	//
	// - **imageDigest**: the image digest
	//
	// - **clusterType**: the cluster type
	//
	// - **hostIp**: the public IP address
	//
	// - **pod**: the pod
	//
	// - **podIp**: the pod IP address
	//
	// - **containerId**: the container ID
	//
	// - **vulStatus**: whether the container has vulnerabilities
	//
	// - **alarmStatus**: whether the container has security alerts
	//
	// - **riskStatus**: whether the container has risks
	//
	// - **riskLevel**: the risk level of the container
	//
	// - **containerScope**: the container type
	//
	// example:
	//
	// clusterName
	ContainerFieldName *string `json:"ContainerFieldName,omitempty" xml:"ContainerFieldName,omitempty"`
	// The value of the container search field.
	//
	// example:
	//
	// arms-prom-operator
	ContainerFieldValue *string `json:"ContainerFieldValue,omitempty" xml:"ContainerFieldValue,omitempty"`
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
	// 113.108.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeAssetsSecurityEventSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAssetsSecurityEventSummaryRequest) GoString() string {
	return s.String()
}

func (s *DescribeAssetsSecurityEventSummaryRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *DescribeAssetsSecurityEventSummaryRequest) GetContainerFieldName() *string {
	return s.ContainerFieldName
}

func (s *DescribeAssetsSecurityEventSummaryRequest) GetContainerFieldValue() *string {
	return s.ContainerFieldValue
}

func (s *DescribeAssetsSecurityEventSummaryRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeAssetsSecurityEventSummaryRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeAssetsSecurityEventSummaryRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeAssetsSecurityEventSummaryRequest) SetClusterId(v string) *DescribeAssetsSecurityEventSummaryRequest {
	s.ClusterId = &v
	return s
}

func (s *DescribeAssetsSecurityEventSummaryRequest) SetContainerFieldName(v string) *DescribeAssetsSecurityEventSummaryRequest {
	s.ContainerFieldName = &v
	return s
}

func (s *DescribeAssetsSecurityEventSummaryRequest) SetContainerFieldValue(v string) *DescribeAssetsSecurityEventSummaryRequest {
	s.ContainerFieldValue = &v
	return s
}

func (s *DescribeAssetsSecurityEventSummaryRequest) SetResourceDirectoryAccountId(v int64) *DescribeAssetsSecurityEventSummaryRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeAssetsSecurityEventSummaryRequest) SetResourceOwnerId(v int64) *DescribeAssetsSecurityEventSummaryRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeAssetsSecurityEventSummaryRequest) SetSourceIp(v string) *DescribeAssetsSecurityEventSummaryRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeAssetsSecurityEventSummaryRequest) Validate() error {
	return dara.Validate(s)
}

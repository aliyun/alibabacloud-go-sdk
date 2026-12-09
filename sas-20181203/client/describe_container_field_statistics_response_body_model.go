// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeContainerFieldStatisticsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetContainerGroupedFields(v *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) *DescribeContainerFieldStatisticsResponseBody
	GetContainerGroupedFields() *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields
	SetRequestId(v string) *DescribeContainerFieldStatisticsResponseBody
	GetRequestId() *string
}

type DescribeContainerFieldStatisticsResponseBody struct {
	// The container statistics information.
	ContainerGroupedFields *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields `json:"ContainerGroupedFields,omitempty" xml:"ContainerGroupedFields,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// F8B6F758-BCD4-597A-8A2C-DA5A552C****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeContainerFieldStatisticsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeContainerFieldStatisticsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeContainerFieldStatisticsResponseBody) GetContainerGroupedFields() *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	return s.ContainerGroupedFields
}

func (s *DescribeContainerFieldStatisticsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeContainerFieldStatisticsResponseBody) SetContainerGroupedFields(v *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) *DescribeContainerFieldStatisticsResponseBody {
	s.ContainerGroupedFields = v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBody) SetRequestId(v string) *DescribeContainerFieldStatisticsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBody) Validate() error {
	if s.ContainerGroupedFields != nil {
		if err := s.ContainerGroupedFields.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields struct {
	// The number of applications.
	//
	// example:
	//
	// 3
	AppCount *int32 `json:"AppCount,omitempty" xml:"AppCount,omitempty"`
	// The number of clusters.
	//
	// example:
	//
	// 1
	ClusterCount *int32 `json:"ClusterCount,omitempty" xml:"ClusterCount,omitempty"`
	// The number of containers.
	//
	// example:
	//
	// 1
	ContainerCount *int32 `json:"ContainerCount,omitempty" xml:"ContainerCount,omitempty"`
	// The number of images.
	//
	// example:
	//
	// 3
	ImageCount *int32 `json:"ImageCount,omitempty" xml:"ImageCount,omitempty"`
	// The new installation policy version allowed by the server.
	//
	// example:
	//
	// cloud-k8s-install-v2
	InstallPolicyVersion *string `json:"InstallPolicyVersion,omitempty" xml:"InstallPolicyVersion,omitempty"`
	// The number of instances.
	//
	// example:
	//
	// 1
	InstanceCount *int32 `json:"InstanceCount,omitempty" xml:"InstanceCount,omitempty"`
	// The number of namespaces.
	//
	// example:
	//
	// 3
	NamespaceCount *int32 `json:"NamespaceCount,omitempty" xml:"NamespaceCount,omitempty"`
	// The number of pods.
	//
	// example:
	//
	// 1
	PodCount *int32 `json:"PodCount,omitempty" xml:"PodCount,omitempty"`
	// The number of at-risk applications.
	//
	// example:
	//
	// 1
	RiskAppCount *int32 `json:"RiskAppCount,omitempty" xml:"RiskAppCount,omitempty"`
	// The number of at-risk clusters calculated based on the existing statistical criteria. Only clusters with a riskLevel of 0 are excluded, and clusters with an empty riskLevel are included. This count does not indicate that clusters with unknown risks have completed risk assessment.
	//
	// example:
	//
	// 1
	RiskClusterCount *int32 `json:"RiskClusterCount,omitempty" xml:"RiskClusterCount,omitempty"`
	// The number of at-risk containers.
	//
	// example:
	//
	// 1
	RiskContainerCount *int32 `json:"RiskContainerCount,omitempty" xml:"RiskContainerCount,omitempty"`
	// The number of at-risk images.
	//
	// example:
	//
	// 1
	RiskImageCount *int32 `json:"RiskImageCount,omitempty" xml:"RiskImageCount,omitempty"`
	// The number of at-risk instances.
	//
	// example:
	//
	// 3
	RiskInstanceCount *int32 `json:"RiskInstanceCount,omitempty" xml:"RiskInstanceCount,omitempty"`
	// The number of at-risk pods.
	//
	// example:
	//
	// 2
	RiskPodCount *int32 `json:"RiskPodCount,omitempty" xml:"RiskPodCount,omitempty"`
	// Specifies whether the backend structure and unified directory capabilities are ready. If the value is false, the frontend uses the original entry point.
	UnifiedListSupported *bool `json:"UnifiedListSupported,omitempty" xml:"UnifiedListSupported,omitempty"`
	// The vendor cluster statistics aggregated by the same filter domain, which are not extrapolated from the current page.
	VendorSummaries []*DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries `json:"VendorSummaries,omitempty" xml:"VendorSummaries,omitempty" type:"Repeated"`
}

func (s DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) String() string {
	return dara.Prettify(s)
}

func (s DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GoString() string {
	return s.String()
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetAppCount() *int32 {
	return s.AppCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetClusterCount() *int32 {
	return s.ClusterCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetContainerCount() *int32 {
	return s.ContainerCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetImageCount() *int32 {
	return s.ImageCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetInstallPolicyVersion() *string {
	return s.InstallPolicyVersion
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetInstanceCount() *int32 {
	return s.InstanceCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetNamespaceCount() *int32 {
	return s.NamespaceCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetPodCount() *int32 {
	return s.PodCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetRiskAppCount() *int32 {
	return s.RiskAppCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetRiskClusterCount() *int32 {
	return s.RiskClusterCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetRiskContainerCount() *int32 {
	return s.RiskContainerCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetRiskImageCount() *int32 {
	return s.RiskImageCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetRiskInstanceCount() *int32 {
	return s.RiskInstanceCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetRiskPodCount() *int32 {
	return s.RiskPodCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetUnifiedListSupported() *bool {
	return s.UnifiedListSupported
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) GetVendorSummaries() []*DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries {
	return s.VendorSummaries
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetAppCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.AppCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetClusterCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.ClusterCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetContainerCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.ContainerCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetImageCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.ImageCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetInstallPolicyVersion(v string) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.InstallPolicyVersion = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetInstanceCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.InstanceCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetNamespaceCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.NamespaceCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetPodCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.PodCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetRiskAppCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.RiskAppCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetRiskClusterCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.RiskClusterCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetRiskContainerCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.RiskContainerCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetRiskImageCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.RiskImageCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetRiskInstanceCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.RiskInstanceCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetRiskPodCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.RiskPodCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetUnifiedListSupported(v bool) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.UnifiedListSupported = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) SetVendorSummaries(v []*DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields {
	s.VendorSummaries = v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFields) Validate() error {
	if s.VendorSummaries != nil {
		for _, item := range s.VendorSummaries {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries struct {
	// The total number of eligible clusters.
	//
	// example:
	//
	// 3
	ClusterCount *int32 `json:"ClusterCount,omitempty" xml:"ClusterCount,omitempty"`
	// The number of clusters where no client is explicitly detected. Clusters with unknown status are not included.
	//
	// example:
	//
	// 1
	PendingInstallCount *int32 `json:"PendingInstallCount,omitempty" xml:"PendingInstallCount,omitempty"`
	// The cloud vendor ID.
	//
	// example:
	//
	// 7
	Vendor *int32 `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries) String() string {
	return dara.Prettify(s)
}

func (s DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries) GoString() string {
	return s.String()
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries) GetClusterCount() *int32 {
	return s.ClusterCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries) GetPendingInstallCount() *int32 {
	return s.PendingInstallCount
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries) GetVendor() *int32 {
	return s.Vendor
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries) SetClusterCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries {
	s.ClusterCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries) SetPendingInstallCount(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries {
	s.PendingInstallCount = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries) SetVendor(v int32) *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries {
	s.Vendor = &v
	return s
}

func (s *DescribeContainerFieldStatisticsResponseBodyContainerGroupedFieldsVendorSummaries) Validate() error {
	return dara.Validate(s)
}

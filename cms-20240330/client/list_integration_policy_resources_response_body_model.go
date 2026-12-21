// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIntegrationPolicyResourcesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ListIntegrationPolicyResourcesResponseBody
	GetRequestId() *string
	SetResources(v []*ListIntegrationPolicyResourcesResponseBodyResources) *ListIntegrationPolicyResourcesResponseBody
	GetResources() []*ListIntegrationPolicyResourcesResponseBodyResources
}

type ListIntegrationPolicyResourcesResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// CD8BA7D6-995D-578D-9941-78B0FECD14B5
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The resource information.
	Resources []*ListIntegrationPolicyResourcesResponseBodyResources `json:"resources,omitempty" xml:"resources,omitempty" type:"Repeated"`
}

func (s ListIntegrationPolicyResourcesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListIntegrationPolicyResourcesResponseBody) GoString() string {
	return s.String()
}

func (s *ListIntegrationPolicyResourcesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListIntegrationPolicyResourcesResponseBody) GetResources() []*ListIntegrationPolicyResourcesResponseBodyResources {
	return s.Resources
}

func (s *ListIntegrationPolicyResourcesResponseBody) SetRequestId(v string) *ListIntegrationPolicyResourcesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListIntegrationPolicyResourcesResponseBody) SetResources(v []*ListIntegrationPolicyResourcesResponseBodyResources) *ListIntegrationPolicyResourcesResponseBody {
	s.Resources = v
	return s
}

func (s *ListIntegrationPolicyResourcesResponseBody) Validate() error {
	if s.Resources != nil {
		for _, item := range s.Resources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListIntegrationPolicyResourcesResponseBodyResources struct {
	// The API version.
	//
	// example:
	//
	// v1
	ApiVersion *string `json:"apiVersion,omitempty" xml:"apiVersion,omitempty"`
	// The name of the current resource. This field is read-only.
	//
	// example:
	//
	// Pod
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The resource metadata.
	Metadata *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Struct"`
	// The resource specification.
	//
	// example:
	//
	// xxxx
	Spec interface{} `json:"spec,omitempty" xml:"spec,omitempty"`
	// The resource status.
	//
	// example:
	//
	// xxx
	Status interface{} `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListIntegrationPolicyResourcesResponseBodyResources) String() string {
	return dara.Prettify(s)
}

func (s ListIntegrationPolicyResourcesResponseBodyResources) GoString() string {
	return s.String()
}

func (s *ListIntegrationPolicyResourcesResponseBodyResources) GetApiVersion() *string {
	return s.ApiVersion
}

func (s *ListIntegrationPolicyResourcesResponseBodyResources) GetKind() *string {
	return s.Kind
}

func (s *ListIntegrationPolicyResourcesResponseBodyResources) GetMetadata() *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata {
	return s.Metadata
}

func (s *ListIntegrationPolicyResourcesResponseBodyResources) GetSpec() interface{} {
	return s.Spec
}

func (s *ListIntegrationPolicyResourcesResponseBodyResources) GetStatus() interface{} {
	return s.Status
}

func (s *ListIntegrationPolicyResourcesResponseBodyResources) SetApiVersion(v string) *ListIntegrationPolicyResourcesResponseBodyResources {
	s.ApiVersion = &v
	return s
}

func (s *ListIntegrationPolicyResourcesResponseBodyResources) SetKind(v string) *ListIntegrationPolicyResourcesResponseBodyResources {
	s.Kind = &v
	return s
}

func (s *ListIntegrationPolicyResourcesResponseBodyResources) SetMetadata(v *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata) *ListIntegrationPolicyResourcesResponseBodyResources {
	s.Metadata = v
	return s
}

func (s *ListIntegrationPolicyResourcesResponseBodyResources) SetSpec(v interface{}) *ListIntegrationPolicyResourcesResponseBodyResources {
	s.Spec = v
	return s
}

func (s *ListIntegrationPolicyResourcesResponseBodyResources) SetStatus(v interface{}) *ListIntegrationPolicyResourcesResponseBodyResources {
	s.Status = v
	return s
}

func (s *ListIntegrationPolicyResourcesResponseBodyResources) Validate() error {
	if s.Metadata != nil {
		if err := s.Metadata.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListIntegrationPolicyResourcesResponseBodyResourcesMetadata struct {
	// The annotations.
	//
	// example:
	//
	// {"prometheus.io/path":"/metrics"}
	Annotations map[string]*string `json:"annotations,omitempty" xml:"annotations,omitempty"`
	// The labels of the resource.
	//
	// example:
	//
	// {"app":"cms-exporter"}
	Labels map[string]*string `json:"labels,omitempty" xml:"labels,omitempty"`
	// The name of the resource.
	//
	// example:
	//
	// mysql-exporter
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The namespace of the resource.
	//
	// example:
	//
	// arms-prom
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
}

func (s ListIntegrationPolicyResourcesResponseBodyResourcesMetadata) String() string {
	return dara.Prettify(s)
}

func (s ListIntegrationPolicyResourcesResponseBodyResourcesMetadata) GoString() string {
	return s.String()
}

func (s *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata) GetAnnotations() map[string]*string {
	return s.Annotations
}

func (s *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata) GetLabels() map[string]*string {
	return s.Labels
}

func (s *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata) GetName() *string {
	return s.Name
}

func (s *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata) GetNamespace() *string {
	return s.Namespace
}

func (s *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata) SetAnnotations(v map[string]*string) *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata {
	s.Annotations = v
	return s
}

func (s *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata) SetLabels(v map[string]*string) *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata {
	s.Labels = v
	return s
}

func (s *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata) SetName(v string) *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata {
	s.Name = &v
	return s
}

func (s *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata) SetNamespace(v string) *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata {
	s.Namespace = &v
	return s
}

func (s *ListIntegrationPolicyResourcesResponseBodyResourcesMetadata) Validate() error {
	return dara.Validate(s)
}

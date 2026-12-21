// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListManagedCollectorRuntimeVersionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetItems(v []*ListManagedCollectorRuntimeVersionsResponseBodyItems) *ListManagedCollectorRuntimeVersionsResponseBody
	GetItems() []*ListManagedCollectorRuntimeVersionsResponseBodyItems
	SetMaxResults(v int32) *ListManagedCollectorRuntimeVersionsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListManagedCollectorRuntimeVersionsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListManagedCollectorRuntimeVersionsResponseBody
	GetRequestId() *string
}

type ListManagedCollectorRuntimeVersionsResponseBody struct {
	// The query results on the current page. To query the next page, use the nextToken value returned in the response.
	Items []*ListManagedCollectorRuntimeVersionsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The actual page size used. If this parameter is omitted or set to 0, the default value 20 is used. The maximum value is 100.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. An empty value indicates that no more pages are available.
	//
	// example:
	//
	// MDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDowLjE2NS4w
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The unique identifier of the request. You can use this ID to locate the request on the server and troubleshoot issues.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListManagedCollectorRuntimeVersionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorRuntimeVersionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorRuntimeVersionsResponseBody) GetItems() []*ListManagedCollectorRuntimeVersionsResponseBodyItems {
	return s.Items
}

func (s *ListManagedCollectorRuntimeVersionsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListManagedCollectorRuntimeVersionsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListManagedCollectorRuntimeVersionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListManagedCollectorRuntimeVersionsResponseBody) SetItems(v []*ListManagedCollectorRuntimeVersionsResponseBodyItems) *ListManagedCollectorRuntimeVersionsResponseBody {
	s.Items = v
	return s
}

func (s *ListManagedCollectorRuntimeVersionsResponseBody) SetMaxResults(v int32) *ListManagedCollectorRuntimeVersionsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListManagedCollectorRuntimeVersionsResponseBody) SetNextToken(v string) *ListManagedCollectorRuntimeVersionsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListManagedCollectorRuntimeVersionsResponseBody) SetRequestId(v string) *ListManagedCollectorRuntimeVersionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListManagedCollectorRuntimeVersionsResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListManagedCollectorRuntimeVersionsResponseBodyItems struct {
	// The open-source version number of the Collector. The available values are returned by the ListManagedCollectorRuntimeVersions operation in the current region. When you switch versions, you must also submit a complete configYaml that matches the target version.
	//
	// example:
	//
	// 0.165.0
	CollectorVersion *string `json:"collectorVersion,omitempty" xml:"collectorVersion,omitempty"`
	// The list of component names supported by the current Collector version.
	//
	// example:
	//
	// ["otlp"]
	Components []*string `json:"components,omitempty" xml:"components,omitempty" type:"Repeated"`
	// The initial native YAML example for this version. Before you create an instance, adjust the example based on the actual receiving protocol and data processing requirements, and submit it as configYaml.
	//
	// example:
	//
	// receivers:\n  otlp:\n    protocols:\n      grpc: {}\n      http: {}\nprocessors:\n  batch: {}\nservice:\n  pipelines:\n    traces:\n      receivers: [otlp]\n      processors: [batch]\n      exporters: [otlp_grpc/arms]\n
	ExampleYaml *string `json:"exampleYaml,omitempty" xml:"exampleYaml,omitempty"`
	// Specifies whether the Collector version is recommended in the current region. A value of true indicates that the version is recommended. A value of false indicates that the version is available but not recommended.
	//
	// example:
	//
	// true
	Recommended *bool `json:"recommended,omitempty" xml:"recommended,omitempty"`
}

func (s ListManagedCollectorRuntimeVersionsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorRuntimeVersionsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorRuntimeVersionsResponseBodyItems) GetCollectorVersion() *string {
	return s.CollectorVersion
}

func (s *ListManagedCollectorRuntimeVersionsResponseBodyItems) GetComponents() []*string {
	return s.Components
}

func (s *ListManagedCollectorRuntimeVersionsResponseBodyItems) GetExampleYaml() *string {
	return s.ExampleYaml
}

func (s *ListManagedCollectorRuntimeVersionsResponseBodyItems) GetRecommended() *bool {
	return s.Recommended
}

func (s *ListManagedCollectorRuntimeVersionsResponseBodyItems) SetCollectorVersion(v string) *ListManagedCollectorRuntimeVersionsResponseBodyItems {
	s.CollectorVersion = &v
	return s
}

func (s *ListManagedCollectorRuntimeVersionsResponseBodyItems) SetComponents(v []*string) *ListManagedCollectorRuntimeVersionsResponseBodyItems {
	s.Components = v
	return s
}

func (s *ListManagedCollectorRuntimeVersionsResponseBodyItems) SetExampleYaml(v string) *ListManagedCollectorRuntimeVersionsResponseBodyItems {
	s.ExampleYaml = &v
	return s
}

func (s *ListManagedCollectorRuntimeVersionsResponseBodyItems) SetRecommended(v bool) *ListManagedCollectorRuntimeVersionsResponseBodyItems {
	s.Recommended = &v
	return s
}

func (s *ListManagedCollectorRuntimeVersionsResponseBodyItems) Validate() error {
	return dara.Validate(s)
}

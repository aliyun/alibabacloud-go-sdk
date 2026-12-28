// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPrometheusClustersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListPrometheusClustersResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListPrometheusClustersResponseBody
	GetNextToken() *string
	SetPrometheusClusters(v []*ListPrometheusClustersResponseBodyPrometheusClusters) *ListPrometheusClustersResponseBody
	GetPrometheusClusters() []*ListPrometheusClustersResponseBodyPrometheusClusters
	SetRequestId(v string) *ListPrometheusClustersResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListPrometheusClustersResponseBody
	GetTotalCount() *int32
}

type ListPrometheusClustersResponseBody struct {
	// The maximum number of records to return.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The token for the next query.
	//
	// example:
	//
	// 00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The list of Prometheus clusters.
	PrometheusClusters []*ListPrometheusClustersResponseBodyPrometheusClusters `json:"prometheusClusters,omitempty" xml:"prometheusClusters,omitempty" type:"Repeated"`
	// Id of the request
	//
	// example:
	//
	// 123-0F43-23423-AC43-34234
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of instances.
	//
	// example:
	//
	// 10
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListPrometheusClustersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListPrometheusClustersResponseBody) GoString() string {
	return s.String()
}

func (s *ListPrometheusClustersResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListPrometheusClustersResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListPrometheusClustersResponseBody) GetPrometheusClusters() []*ListPrometheusClustersResponseBodyPrometheusClusters {
	return s.PrometheusClusters
}

func (s *ListPrometheusClustersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListPrometheusClustersResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListPrometheusClustersResponseBody) SetMaxResults(v int32) *ListPrometheusClustersResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListPrometheusClustersResponseBody) SetNextToken(v string) *ListPrometheusClustersResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListPrometheusClustersResponseBody) SetPrometheusClusters(v []*ListPrometheusClustersResponseBodyPrometheusClusters) *ListPrometheusClustersResponseBody {
	s.PrometheusClusters = v
	return s
}

func (s *ListPrometheusClustersResponseBody) SetRequestId(v string) *ListPrometheusClustersResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListPrometheusClustersResponseBody) SetTotalCount(v int32) *ListPrometheusClustersResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListPrometheusClustersResponseBody) Validate() error {
	if s.PrometheusClusters != nil {
		for _, item := range s.PrometheusClusters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPrometheusClustersResponseBodyPrometheusClusters struct {
	// The time when the instance was created. The time is in UTC+0 and formatted as yyyy-MM-ddTHH:mmZ.
	//
	// example:
	//
	// 2025-07-22T02:16:38Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The ETL hash algorithm.
	//
	// example:
	//
	// base64
	EtlVersion *string `json:"etlVersion,omitempty" xml:"etlVersion,omitempty"`
	// The billing method. Valid values:
	//
	// - POSTPAY: Pay-as-you-go based on the number of metrics.
	//
	// - POSTPAY_GB: Pay-as-you-go based on the amount of written data.
	//
	// example:
	//
	// POSTPAY
	PaymentType *string `json:"paymentType,omitempty" xml:"paymentType,omitempty"`
	// The name of the Prometheus cluster.
	//
	// example:
	//
	// name1
	PrometheusClusterName *string `json:"prometheusClusterName,omitempty" xml:"prometheusClusterName,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-shenzhen-finance-1
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The number of replicas.
	//
	// example:
	//
	// 2
	Replicas *int32 `json:"replicas,omitempty" xml:"replicas,omitempty"`
	// The user ID.
	//
	// example:
	//
	// 123xxx
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s ListPrometheusClustersResponseBodyPrometheusClusters) String() string {
	return dara.Prettify(s)
}

func (s ListPrometheusClustersResponseBodyPrometheusClusters) GoString() string {
	return s.String()
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) GetEtlVersion() *string {
	return s.EtlVersion
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) GetPaymentType() *string {
	return s.PaymentType
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) GetPrometheusClusterName() *string {
	return s.PrometheusClusterName
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) GetRegionId() *string {
	return s.RegionId
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) GetReplicas() *int32 {
	return s.Replicas
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) GetUserId() *string {
	return s.UserId
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) SetCreateTime(v string) *ListPrometheusClustersResponseBodyPrometheusClusters {
	s.CreateTime = &v
	return s
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) SetEtlVersion(v string) *ListPrometheusClustersResponseBodyPrometheusClusters {
	s.EtlVersion = &v
	return s
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) SetPaymentType(v string) *ListPrometheusClustersResponseBodyPrometheusClusters {
	s.PaymentType = &v
	return s
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) SetPrometheusClusterName(v string) *ListPrometheusClustersResponseBodyPrometheusClusters {
	s.PrometheusClusterName = &v
	return s
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) SetRegionId(v string) *ListPrometheusClustersResponseBodyPrometheusClusters {
	s.RegionId = &v
	return s
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) SetReplicas(v int32) *ListPrometheusClustersResponseBodyPrometheusClusters {
	s.Replicas = &v
	return s
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) SetUserId(v string) *ListPrometheusClustersResponseBodyPrometheusClusters {
	s.UserId = &v
	return s
}

func (s *ListPrometheusClustersResponseBodyPrometheusClusters) Validate() error {
	return dara.Validate(s)
}

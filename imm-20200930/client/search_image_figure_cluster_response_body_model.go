// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSearchImageFigureClusterResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetClusters(v []*SearchImageFigureClusterResponseBodyClusters) *SearchImageFigureClusterResponseBody
	GetClusters() []*SearchImageFigureClusterResponseBodyClusters
	SetRequestId(v string) *SearchImageFigureClusterResponseBody
	GetRequestId() *string
}

type SearchImageFigureClusterResponseBody struct {
	// The array of face clusters.
	Clusters []*SearchImageFigureClusterResponseBodyClusters `json:"Clusters,omitempty" xml:"Clusters,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// C2734912-E6D5-052C-AC67-6A9FD02*****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SearchImageFigureClusterResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SearchImageFigureClusterResponseBody) GoString() string {
	return s.String()
}

func (s *SearchImageFigureClusterResponseBody) GetClusters() []*SearchImageFigureClusterResponseBodyClusters {
	return s.Clusters
}

func (s *SearchImageFigureClusterResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SearchImageFigureClusterResponseBody) SetClusters(v []*SearchImageFigureClusterResponseBodyClusters) *SearchImageFigureClusterResponseBody {
	s.Clusters = v
	return s
}

func (s *SearchImageFigureClusterResponseBody) SetRequestId(v string) *SearchImageFigureClusterResponseBody {
	s.RequestId = &v
	return s
}

func (s *SearchImageFigureClusterResponseBody) Validate() error {
	if s.Clusters != nil {
		for _, item := range s.Clusters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SearchImageFigureClusterResponseBodyClusters struct {
	// The face bounding box information.
	Boundary *Boundary `json:"Boundary,omitempty" xml:"Boundary,omitempty"`
	// The ID of the face cluster that contains faces similar to the face in the bounding box.
	//
	// example:
	//
	// Cluster-ca730577-06b1-42c7-a25b-8f2c7******
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The similarity between the face and the selected face cluster. A larger value indicates a higher similarity. Valid values: 0 to 1.
	//
	// example:
	//
	// 0.87413794
	Similarity *float32 `json:"Similarity,omitempty" xml:"Similarity,omitempty"`
}

func (s SearchImageFigureClusterResponseBodyClusters) String() string {
	return dara.Prettify(s)
}

func (s SearchImageFigureClusterResponseBodyClusters) GoString() string {
	return s.String()
}

func (s *SearchImageFigureClusterResponseBodyClusters) GetBoundary() *Boundary {
	return s.Boundary
}

func (s *SearchImageFigureClusterResponseBodyClusters) GetClusterId() *string {
	return s.ClusterId
}

func (s *SearchImageFigureClusterResponseBodyClusters) GetSimilarity() *float32 {
	return s.Similarity
}

func (s *SearchImageFigureClusterResponseBodyClusters) SetBoundary(v *Boundary) *SearchImageFigureClusterResponseBodyClusters {
	s.Boundary = v
	return s
}

func (s *SearchImageFigureClusterResponseBodyClusters) SetClusterId(v string) *SearchImageFigureClusterResponseBodyClusters {
	s.ClusterId = &v
	return s
}

func (s *SearchImageFigureClusterResponseBodyClusters) SetSimilarity(v float32) *SearchImageFigureClusterResponseBodyClusters {
	s.Similarity = &v
	return s
}

func (s *SearchImageFigureClusterResponseBodyClusters) Validate() error {
	if s.Boundary != nil {
		if err := s.Boundary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

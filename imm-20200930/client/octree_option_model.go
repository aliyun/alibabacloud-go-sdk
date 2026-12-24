// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOctreeOption interface {
	dara.Model
	String() string
	GoString() string
	SetDoVoxelGridDownDownSampling(v bool) *OctreeOption
	GetDoVoxelGridDownDownSampling() *bool
	SetLibraryName(v string) *OctreeOption
	GetLibraryName() *string
	SetOctreeResolution(v float64) *OctreeOption
	GetOctreeResolution() *float64
	SetPointResolution(v float64) *OctreeOption
	GetPointResolution() *float64
}

type OctreeOption struct {
	// Specifies whether to downsample the point cloud file. Valid values:
	//
	// - true: Downsamples the point cloud file. The coordinates of the center point of a voxel replace the coordinates of all points within the voxel, and the color is represented by the average color of all points within the voxel. In this case, PointResolution does not take effect.
	//
	// - false: Performs detail encoding to encode the specific coordinates and colors within a voxel. This is implemented by calculating the offset of each point in the voxel from the lower-left corner of the voxel and using integer division by PointResolution to obtain integer coordinates. For colors, the color residual of each point relative to the average color within the voxel is encoded.
	//
	// example:
	//
	// false
	DoVoxelGridDownDownSampling *bool `json:"DoVoxelGridDownDownSampling,omitempty" xml:"DoVoxelGridDownDownSampling,omitempty"`
	// Currently, the octree only supports pcl. Default value: pcl.
	//
	// example:
	//
	// pcl
	LibraryName *string `json:"LibraryName,omitempty" xml:"LibraryName,omitempty"`
	// The minimum block size for octree partitioning, which is the edge length of a voxel. Default value: 0.01.
	//
	// example:
	//
	// 0.01
	OctreeResolution *float64 `json:"OctreeResolution,omitempty" xml:"OctreeResolution,omitempty"`
	// The point cloud resolution. This variable determines the precision of point coordinates during encoding. Default value: 0.01.
	//
	// example:
	//
	// 0.01
	PointResolution *float64 `json:"PointResolution,omitempty" xml:"PointResolution,omitempty"`
}

func (s OctreeOption) String() string {
	return dara.Prettify(s)
}

func (s OctreeOption) GoString() string {
	return s.String()
}

func (s *OctreeOption) GetDoVoxelGridDownDownSampling() *bool {
	return s.DoVoxelGridDownDownSampling
}

func (s *OctreeOption) GetLibraryName() *string {
	return s.LibraryName
}

func (s *OctreeOption) GetOctreeResolution() *float64 {
	return s.OctreeResolution
}

func (s *OctreeOption) GetPointResolution() *float64 {
	return s.PointResolution
}

func (s *OctreeOption) SetDoVoxelGridDownDownSampling(v bool) *OctreeOption {
	s.DoVoxelGridDownDownSampling = &v
	return s
}

func (s *OctreeOption) SetLibraryName(v string) *OctreeOption {
	s.LibraryName = &v
	return s
}

func (s *OctreeOption) SetOctreeResolution(v float64) *OctreeOption {
	s.OctreeResolution = &v
	return s
}

func (s *OctreeOption) SetPointResolution(v float64) *OctreeOption {
	s.PointResolution = &v
	return s
}

func (s *OctreeOption) Validate() error {
	return dara.Validate(s)
}

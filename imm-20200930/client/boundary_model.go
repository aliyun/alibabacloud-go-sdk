// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBoundary interface {
	dara.Model
	String() string
	GoString() string
	SetHeight(v int64) *Boundary
	GetHeight() *int64
	SetLeft(v int64) *Boundary
	GetLeft() *int64
	SetPolygon(v []*PointInt64) *Boundary
	GetPolygon() []*PointInt64
	SetTop(v int64) *Boundary
	GetTop() *int64
	SetWidth(v int64) *Boundary
	GetWidth() *int64
}

type Boundary struct {
	// The height in pixels (px).
	//
	// example:
	//
	// 300
	Height *int64 `json:"Height,omitempty" xml:"Height,omitempty"`
	// The distance of the vertex X-coordinate from the left edge, in pixels (px).
	//
	// example:
	//
	// 10
	Left *int64 `json:"Left,omitempty" xml:"Left,omitempty"`
	// The closed polygon area enclosed by multiple points. This is valid when the boundary describes a polygon box instead of a rectangular box. 	Notice: This field and the rectangular area parameters composed of Width, Height, Left, and Top are mutually exclusive. The boundary description can only be a rectangular box or a polygon box, and the specific type matches the shape of the box content.
	Polygon []*PointInt64 `json:"Polygon,omitempty" xml:"Polygon,omitempty" type:"Repeated"`
	// The distance of the vertex Y-coordinate from the top edge, in pixels (px).
	//
	// example:
	//
	// 30
	Top *int64 `json:"Top,omitempty" xml:"Top,omitempty"`
	// The width in pixels (px).
	//
	// example:
	//
	// 200
	Width *int64 `json:"Width,omitempty" xml:"Width,omitempty"`
}

func (s Boundary) String() string {
	return dara.Prettify(s)
}

func (s Boundary) GoString() string {
	return s.String()
}

func (s *Boundary) GetHeight() *int64 {
	return s.Height
}

func (s *Boundary) GetLeft() *int64 {
	return s.Left
}

func (s *Boundary) GetPolygon() []*PointInt64 {
	return s.Polygon
}

func (s *Boundary) GetTop() *int64 {
	return s.Top
}

func (s *Boundary) GetWidth() *int64 {
	return s.Width
}

func (s *Boundary) SetHeight(v int64) *Boundary {
	s.Height = &v
	return s
}

func (s *Boundary) SetLeft(v int64) *Boundary {
	s.Left = &v
	return s
}

func (s *Boundary) SetPolygon(v []*PointInt64) *Boundary {
	s.Polygon = v
	return s
}

func (s *Boundary) SetTop(v int64) *Boundary {
	s.Top = &v
	return s
}

func (s *Boundary) SetWidth(v int64) *Boundary {
	s.Width = &v
	return s
}

func (s *Boundary) Validate() error {
	if s.Polygon != nil {
		for _, item := range s.Polygon {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

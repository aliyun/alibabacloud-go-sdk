// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTargetImage interface {
	dara.Model
	String() string
	GoString() string
	SetAnimations(v []*TargetImageAnimations) *TargetImage
	GetAnimations() []*TargetImageAnimations
	SetSnapshots(v []*TargetImageSnapshots) *TargetImage
	GetSnapshots() []*TargetImageSnapshots
	SetSprites(v []*TargetImageSprites) *TargetImage
	GetSprites() []*TargetImageSprites
}

type TargetImage struct {
	// The list of animated image processing configurations.
	Animations []*TargetImageAnimations `json:"Animations,omitempty" xml:"Animations,omitempty" type:"Repeated"`
	// The list of snapshot processing configurations.
	Snapshots []*TargetImageSnapshots `json:"Snapshots,omitempty" xml:"Snapshots,omitempty" type:"Repeated"`
	// The sprite processing list.
	Sprites []*TargetImageSprites `json:"Sprites,omitempty" xml:"Sprites,omitempty" type:"Repeated"`
}

func (s TargetImage) String() string {
	return dara.Prettify(s)
}

func (s TargetImage) GoString() string {
	return s.String()
}

func (s *TargetImage) GetAnimations() []*TargetImageAnimations {
	return s.Animations
}

func (s *TargetImage) GetSnapshots() []*TargetImageSnapshots {
	return s.Snapshots
}

func (s *TargetImage) GetSprites() []*TargetImageSprites {
	return s.Sprites
}

func (s *TargetImage) SetAnimations(v []*TargetImageAnimations) *TargetImage {
	s.Animations = v
	return s
}

func (s *TargetImage) SetSnapshots(v []*TargetImageSnapshots) *TargetImage {
	s.Snapshots = v
	return s
}

func (s *TargetImage) SetSprites(v []*TargetImageSprites) *TargetImage {
	s.Sprites = v
	return s
}

func (s *TargetImage) Validate() error {
	if s.Animations != nil {
		for _, item := range s.Animations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Snapshots != nil {
		for _, item := range s.Snapshots {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Sprites != nil {
		for _, item := range s.Sprites {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TargetImageAnimations struct {
	// The format of the output animated image. Valid values:
	//
	// - gif
	//
	// - webp
	//
	// This parameter is required.
	//
	// example:
	//
	// gif
	Format *string `json:"Format,omitempty" xml:"Format,omitempty"`
	// The frame rate of the animated image. You can use this parameter together with the Interval parameter to speed up or slow down the animated image.
	//
	// example:
	//
	// 25
	FrameRate *float64 `json:"FrameRate,omitempty" xml:"FrameRate,omitempty"`
	// The height of the animated image. By default, the original height is retained. The meaning varies based on whether the value is an integer or a decimal:
	//
	//
	// - Integer: the pixel value, in pixels (px). Valid values: [1,4096].
	//
	// - Decimal: the ratio relative to the height of the output image resolution. Valid values: (0,1).
	//
	// example:
	//
	// 960
	Height *float64 `json:"Height,omitempty" xml:"Height,omitempty"`
	// The frame extraction interval, in seconds.
	//
	// example:
	//
	// 0.5
	Interval *float64 `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// The number of frames to extract. A value of 0 indicates that frames are extracted until the end of the video. Default value: 0.
	//
	// example:
	//
	// 100
	Number *int32 `json:"Number,omitempty" xml:"Number,omitempty"`
	// The scaling mode. Valid values:
	//
	// - stretch (default): stretches the image to fill the area.
	//
	// - crop: scales and crops the image.
	//
	// - fill: scales the image and retains black borders.
	//
	// - fit: scales the image without retaining black borders.
	//
	// example:
	//
	// crop
	ScaleType *string `json:"ScaleType,omitempty" xml:"ScaleType,omitempty"`
	// The start time for extracting frames for the animated image, in seconds. Default value: 0.
	//
	// example:
	//
	// 0
	StartTime *float64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The OSS URL where the animated image is saved.
	//
	// The URL format is oss://bucket/object, where bucket is the name of the OSS bucket that resides in the same region as the current project, and object is the full path of the file including the file name extension.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://test-bucket/animations
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
	// The width of the animated image. By default, the original width is retained. The meaning varies based on whether the value is an integer or a decimal:
	//
	// - Integer: the pixel value, in pixels (px). Valid values: [1,4096].
	//
	// - Decimal: the ratio relative to the width of the output image resolution. Valid values: (0,1).
	//
	// example:
	//
	// 1280
	Width *float64 `json:"Width,omitempty" xml:"Width,omitempty"`
}

func (s TargetImageAnimations) String() string {
	return dara.Prettify(s)
}

func (s TargetImageAnimations) GoString() string {
	return s.String()
}

func (s *TargetImageAnimations) GetFormat() *string {
	return s.Format
}

func (s *TargetImageAnimations) GetFrameRate() *float64 {
	return s.FrameRate
}

func (s *TargetImageAnimations) GetHeight() *float64 {
	return s.Height
}

func (s *TargetImageAnimations) GetInterval() *float64 {
	return s.Interval
}

func (s *TargetImageAnimations) GetNumber() *int32 {
	return s.Number
}

func (s *TargetImageAnimations) GetScaleType() *string {
	return s.ScaleType
}

func (s *TargetImageAnimations) GetStartTime() *float64 {
	return s.StartTime
}

func (s *TargetImageAnimations) GetURI() *string {
	return s.URI
}

func (s *TargetImageAnimations) GetWidth() *float64 {
	return s.Width
}

func (s *TargetImageAnimations) SetFormat(v string) *TargetImageAnimations {
	s.Format = &v
	return s
}

func (s *TargetImageAnimations) SetFrameRate(v float64) *TargetImageAnimations {
	s.FrameRate = &v
	return s
}

func (s *TargetImageAnimations) SetHeight(v float64) *TargetImageAnimations {
	s.Height = &v
	return s
}

func (s *TargetImageAnimations) SetInterval(v float64) *TargetImageAnimations {
	s.Interval = &v
	return s
}

func (s *TargetImageAnimations) SetNumber(v int32) *TargetImageAnimations {
	s.Number = &v
	return s
}

func (s *TargetImageAnimations) SetScaleType(v string) *TargetImageAnimations {
	s.ScaleType = &v
	return s
}

func (s *TargetImageAnimations) SetStartTime(v float64) *TargetImageAnimations {
	s.StartTime = &v
	return s
}

func (s *TargetImageAnimations) SetURI(v string) *TargetImageAnimations {
	s.URI = &v
	return s
}

func (s *TargetImageAnimations) SetWidth(v float64) *TargetImageAnimations {
	s.Width = &v
	return s
}

func (s *TargetImageAnimations) Validate() error {
	return dara.Validate(s)
}

type TargetImageSnapshots struct {
	// The format of the snapshots. Valid values:
	//
	// - jpg
	//
	// - png
	//
	// This parameter is required.
	//
	// example:
	//
	// jpg
	Format *string `json:"Format,omitempty" xml:"Format,omitempty"`
	// The height of the image. By default, the height of the source video is retained. The meaning varies based on whether the value is an integer or a decimal:
	//
	// - Integer: the pixel value, in pixels (px). Valid values: [1,4096].
	//
	// - Decimal: the ratio relative to the height of the output image resolution. Valid values: (0,1).
	//
	// example:
	//
	// 960
	Height *float64 `json:"Height,omitempty" xml:"Height,omitempty"`
	// The time interval for extracting video snapshots, in seconds.
	//
	// example:
	//
	// 0.5
	Interval *float64 `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// The snapshot extraction mode for sprite sub-images. Valid values:
	//
	// - interval (default): the fixed time interval mode. The snapshot interval is determined by the Interval parameter.
	//
	// - keyframe: the keyframe mode. Only IDR frames in the source video are extracted. In this mode, the Interval parameter is invalid.
	//
	// - average: the average mode. Snapshots are extracted at uniform time intervals based on the Number parameter. In this mode, the Interval parameter is invalid.
	//
	// - dhash: the dhash mode. Based on the Number parameter, this mode extracts the top N frames whose content changes exceed the Threshold parameter on the basis of fixed time interval snapshot extraction.
	//
	//     > If the Number parameter is set to 0, all frames whose content changes exceed the Threshold parameter are extracted.
	//
	// example:
	//
	// interval
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The number of snapshots to extract. Default value: 0, which indicates that snapshots are extracted until the end of the video.
	//
	// example:
	//
	// 10
	Number *int32 `json:"Number,omitempty" xml:"Number,omitempty"`
	// The scaling mode. Valid values:
	//
	// - stretch (default): stretches the image to fill the area.
	//
	// - crop: scales and crops the image.
	//
	// - fill: scales the image and retains black borders.
	//
	// - fit: scales the image without retaining black borders.
	//
	// example:
	//
	// crop
	ScaleType *string `json:"ScaleType,omitempty" xml:"ScaleType,omitempty"`
	// The start time for extracting video snapshots, in seconds. Default value: 0, which indicates that the extraction starts from the beginning of the video.
	//
	// example:
	//
	// 0
	StartTime *float64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The snapshot extraction threshold. A larger value results in fewer extracted snapshots. Valid values: 0 to 100. Default value: 0.
	//
	// > - This parameter is valid only when the dhash snapshot extraction mode is used.
	//
	// > - The dhash mode is sensitive to the threshold. Set this parameter to 25 or less and adjust it based on the specific scenario.
	//
	// example:
	//
	// 0
	Threshold *int32 `json:"Threshold,omitempty" xml:"Threshold,omitempty"`
	// The OSS URL where the snapshots are saved.
	//
	// The URL format is oss://bucket/object, where bucket is the name of the OSS bucket that resides in the same region as the current project, and object is the full path of the file including the file name extension.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://test-bucket/snapshots
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
	// The width of the image. By default, the width of the source video is retained. The meaning varies based on whether the value is an integer or a decimal:
	//
	// - Integer: the pixel value, in pixels (px). Valid values: [1,4096].
	//
	// - Decimal: the ratio relative to the width of the output image resolution. Valid values: (0,1).
	//
	// example:
	//
	// 1280
	Width *float64 `json:"Width,omitempty" xml:"Width,omitempty"`
}

func (s TargetImageSnapshots) String() string {
	return dara.Prettify(s)
}

func (s TargetImageSnapshots) GoString() string {
	return s.String()
}

func (s *TargetImageSnapshots) GetFormat() *string {
	return s.Format
}

func (s *TargetImageSnapshots) GetHeight() *float64 {
	return s.Height
}

func (s *TargetImageSnapshots) GetInterval() *float64 {
	return s.Interval
}

func (s *TargetImageSnapshots) GetMode() *string {
	return s.Mode
}

func (s *TargetImageSnapshots) GetNumber() *int32 {
	return s.Number
}

func (s *TargetImageSnapshots) GetScaleType() *string {
	return s.ScaleType
}

func (s *TargetImageSnapshots) GetStartTime() *float64 {
	return s.StartTime
}

func (s *TargetImageSnapshots) GetThreshold() *int32 {
	return s.Threshold
}

func (s *TargetImageSnapshots) GetURI() *string {
	return s.URI
}

func (s *TargetImageSnapshots) GetWidth() *float64 {
	return s.Width
}

func (s *TargetImageSnapshots) SetFormat(v string) *TargetImageSnapshots {
	s.Format = &v
	return s
}

func (s *TargetImageSnapshots) SetHeight(v float64) *TargetImageSnapshots {
	s.Height = &v
	return s
}

func (s *TargetImageSnapshots) SetInterval(v float64) *TargetImageSnapshots {
	s.Interval = &v
	return s
}

func (s *TargetImageSnapshots) SetMode(v string) *TargetImageSnapshots {
	s.Mode = &v
	return s
}

func (s *TargetImageSnapshots) SetNumber(v int32) *TargetImageSnapshots {
	s.Number = &v
	return s
}

func (s *TargetImageSnapshots) SetScaleType(v string) *TargetImageSnapshots {
	s.ScaleType = &v
	return s
}

func (s *TargetImageSnapshots) SetStartTime(v float64) *TargetImageSnapshots {
	s.StartTime = &v
	return s
}

func (s *TargetImageSnapshots) SetThreshold(v int32) *TargetImageSnapshots {
	s.Threshold = &v
	return s
}

func (s *TargetImageSnapshots) SetURI(v string) *TargetImageSnapshots {
	s.URI = &v
	return s
}

func (s *TargetImageSnapshots) SetWidth(v float64) *TargetImageSnapshots {
	s.Width = &v
	return s
}

func (s *TargetImageSnapshots) Validate() error {
	return dara.Validate(s)
}

type TargetImageSprites struct {
	// The format of the sprite. Valid values:
	//
	// - jpg
	//
	// - png
	//
	// This parameter is required.
	//
	// example:
	//
	// jpg
	Format *string `json:"Format,omitempty" xml:"Format,omitempty"`
	// The time interval for extracting video snapshots, in seconds.
	//
	// example:
	//
	// 1
	Interval *float64 `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// The margin between the sub-images and the edge of the sprite. Default value: 2.
	//
	// example:
	//
	// 2
	Margin *int32 `json:"Margin,omitempty" xml:"Margin,omitempty"`
	// The snapshot extraction mode for sprite sub-images. Valid values:
	//
	// - interval (default): the fixed time interval mode. The snapshot interval is determined by the Interval parameter.
	//
	// - keyframe: the keyframe mode. Only IDR frames in the source video are extracted. In this mode, the Interval parameter is invalid.
	//
	// - average: the average mode. Snapshots are extracted at uniform time intervals based on the Number parameter. In this mode, the Interval parameter is invalid.
	//
	// - dhash: the dhash mode. Based on the Number parameter, this mode extracts the top N frames whose content changes exceed the Threshold parameter on the basis of fixed time interval snapshot extraction.
	//
	//    > If the Number parameter is set to 0, all frames whose content changes exceed the Threshold parameter are extracted.
	//
	// example:
	//
	// interval
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The number of sub-images. Default value: 0, which indicates that snapshots are extracted until the end of the video.
	//
	// example:
	//
	// 0
	Number *int32 `json:"Number,omitempty" xml:"Number,omitempty"`
	// The spacing between sub-images. Default value: 2.
	//
	// example:
	//
	// 2
	Pad *int32 `json:"Pad,omitempty" xml:"Pad,omitempty"`
	// The height of a single image. Default value: 1. The meaning varies based on whether the value is an integer or a decimal:
	//
	// - Integer: the pixel value, in pixels (px). Valid values: (1,4096).
	//
	// - Decimal: the ratio relative to the height of the output video resolution. Valid values: (0,1].
	//
	// example:
	//
	// 960
	ScaleHeight *float32 `json:"ScaleHeight,omitempty" xml:"ScaleHeight,omitempty"`
	// The scaling mode. Valid values:
	//
	// - stretch (default): stretches the image to fill the area.
	//
	// - crop: scales and crops the image.
	//
	// - fill: scales the image and retains black borders.
	//
	// - fit: scales the image without retaining black borders.
	//
	// example:
	//
	// crop
	ScaleType *string `json:"ScaleType,omitempty" xml:"ScaleType,omitempty"`
	// The width of a single image. Default value: 1. The meaning varies based on whether the value is an integer or a decimal:
	//
	// - Integer: the pixel value, in pixels (px). Valid values: (1,4096).
	//
	// - Decimal: the ratio relative to the width of the output video resolution. Valid values: (0,1].
	//
	// example:
	//
	// 1280
	ScaleWidth *float32 `json:"ScaleWidth,omitempty" xml:"ScaleWidth,omitempty"`
	// The start time for extracting video snapshots, in seconds. Default value: 0, which indicates that the extraction starts from the beginning of the video.
	//
	// example:
	//
	// 0
	StartTime *float64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The snapshot extraction threshold. A larger value results in fewer extracted snapshots. Valid values: 0 to 100. Default value: 0.
	//
	// > - This parameter is valid only when the dhash snapshot extraction mode is used.
	//
	// > - The dhash mode is sensitive to the threshold. Set this parameter to 25 or less and adjust it based on the specific scenario.
	//
	// example:
	//
	// 0
	Threshold *int32 `json:"Threshold,omitempty" xml:"Threshold,omitempty"`
	// The number of images contained in each column. Default value: 6.
	//
	// example:
	//
	// 6
	TileHeight *int32 `json:"TileHeight,omitempty" xml:"TileHeight,omitempty"`
	// The number of images contained in each row. Default value: 6.
	//
	// example:
	//
	// 6
	TileWidth *int32 `json:"TileWidth,omitempty" xml:"TileWidth,omitempty"`
	// The OSS URL where the sprite is saved.
	//
	// The URL format is oss://bucket/object, where bucket is the name of the OSS bucket that resides in the same region as the current project, and object is the full path of the file including the file name extension.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://test-bucket/sprites
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
}

func (s TargetImageSprites) String() string {
	return dara.Prettify(s)
}

func (s TargetImageSprites) GoString() string {
	return s.String()
}

func (s *TargetImageSprites) GetFormat() *string {
	return s.Format
}

func (s *TargetImageSprites) GetInterval() *float64 {
	return s.Interval
}

func (s *TargetImageSprites) GetMargin() *int32 {
	return s.Margin
}

func (s *TargetImageSprites) GetMode() *string {
	return s.Mode
}

func (s *TargetImageSprites) GetNumber() *int32 {
	return s.Number
}

func (s *TargetImageSprites) GetPad() *int32 {
	return s.Pad
}

func (s *TargetImageSprites) GetScaleHeight() *float32 {
	return s.ScaleHeight
}

func (s *TargetImageSprites) GetScaleType() *string {
	return s.ScaleType
}

func (s *TargetImageSprites) GetScaleWidth() *float32 {
	return s.ScaleWidth
}

func (s *TargetImageSprites) GetStartTime() *float64 {
	return s.StartTime
}

func (s *TargetImageSprites) GetThreshold() *int32 {
	return s.Threshold
}

func (s *TargetImageSprites) GetTileHeight() *int32 {
	return s.TileHeight
}

func (s *TargetImageSprites) GetTileWidth() *int32 {
	return s.TileWidth
}

func (s *TargetImageSprites) GetURI() *string {
	return s.URI
}

func (s *TargetImageSprites) SetFormat(v string) *TargetImageSprites {
	s.Format = &v
	return s
}

func (s *TargetImageSprites) SetInterval(v float64) *TargetImageSprites {
	s.Interval = &v
	return s
}

func (s *TargetImageSprites) SetMargin(v int32) *TargetImageSprites {
	s.Margin = &v
	return s
}

func (s *TargetImageSprites) SetMode(v string) *TargetImageSprites {
	s.Mode = &v
	return s
}

func (s *TargetImageSprites) SetNumber(v int32) *TargetImageSprites {
	s.Number = &v
	return s
}

func (s *TargetImageSprites) SetPad(v int32) *TargetImageSprites {
	s.Pad = &v
	return s
}

func (s *TargetImageSprites) SetScaleHeight(v float32) *TargetImageSprites {
	s.ScaleHeight = &v
	return s
}

func (s *TargetImageSprites) SetScaleType(v string) *TargetImageSprites {
	s.ScaleType = &v
	return s
}

func (s *TargetImageSprites) SetScaleWidth(v float32) *TargetImageSprites {
	s.ScaleWidth = &v
	return s
}

func (s *TargetImageSprites) SetStartTime(v float64) *TargetImageSprites {
	s.StartTime = &v
	return s
}

func (s *TargetImageSprites) SetThreshold(v int32) *TargetImageSprites {
	s.Threshold = &v
	return s
}

func (s *TargetImageSprites) SetTileHeight(v int32) *TargetImageSprites {
	s.TileHeight = &v
	return s
}

func (s *TargetImageSprites) SetTileWidth(v int32) *TargetImageSprites {
	s.TileWidth = &v
	return s
}

func (s *TargetImageSprites) SetURI(v string) *TargetImageSprites {
	s.URI = &v
	return s
}

func (s *TargetImageSprites) Validate() error {
	return dara.Validate(s)
}

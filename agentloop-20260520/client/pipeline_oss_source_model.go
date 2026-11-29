// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPipelineOssSource interface {
	dara.Model
	String() string
	GoString() string
	SetFormat(v string) *PipelineOssSource
	GetFormat() *string
	SetFormatOptions(v map[string]interface{}) *PipelineOssSource
	GetFormatOptions() map[string]interface{}
	SetRegion(v string) *PipelineOssSource
	GetRegion() *string
	SetRoleArn(v string) *PipelineOssSource
	GetRoleArn() *string
	SetUri(v string) *PipelineOssSource
	GetUri() *string
}

type PipelineOssSource struct {
	// The OSS data format. LeRobot identifies the data version from meta/info.json and supports v2.1 in the initial release. MCAP imports exact objects or directories.
	//
	// example:
	//
	// lerobot
	Format *string `json:"format,omitempty" xml:"format,omitempty"`
	// Optional. If omitted or set to {}, the default configurations are used.
	//
	// The following example shows the structure of mcap_mapping, where the key is the camera view and the value is the MCAP topic path.
	//
	// ```json
	//
	// {
	//
	//   "formatOptions": {
	//
	//     "mcap_mapping": {
	//
	//       "video_camera_right": "/example/camera/right",
	//
	//       "video_camera_left": "/example/camera/left",
	//
	//       "video_camera_head": "/example/camera/head"
	//
	//     }
	//
	//   }
	//
	// }
	//
	// ```
	//
	// example:
	//
	// {}
	FormatOptions map[string]interface{} `json:"formatOptions,omitempty" xml:"formatOptions,omitempty"`
	// The region where the OSS bucket is located.
	//
	// example:
	//
	// cn-beijing
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The ARN of the RAM role used to access OSS. The role must belong to the current authenticated account and have the required OSS access permissions for the target data.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/oss-reader
	RoleArn *string `json:"roleArn,omitempty" xml:"roleArn,omitempty"`
	// The OSS URI in the format of oss://<bucket>/<path>. LeRobot accepts package directories or parent directories, and the batch scope includes direct candidate packages in the first batch of OSS list results. MCAP accepts exact object keys ending with .mcap or directories ending with /, where directories match only direct .mcap objects.
	//
	// example:
	//
	// oss://example-bucket/robot-datasets/example/
	Uri *string `json:"uri,omitempty" xml:"uri,omitempty"`
}

func (s PipelineOssSource) String() string {
	return dara.Prettify(s)
}

func (s PipelineOssSource) GoString() string {
	return s.String()
}

func (s *PipelineOssSource) GetFormat() *string {
	return s.Format
}

func (s *PipelineOssSource) GetFormatOptions() map[string]interface{} {
	return s.FormatOptions
}

func (s *PipelineOssSource) GetRegion() *string {
	return s.Region
}

func (s *PipelineOssSource) GetRoleArn() *string {
	return s.RoleArn
}

func (s *PipelineOssSource) GetUri() *string {
	return s.Uri
}

func (s *PipelineOssSource) SetFormat(v string) *PipelineOssSource {
	s.Format = &v
	return s
}

func (s *PipelineOssSource) SetFormatOptions(v map[string]interface{}) *PipelineOssSource {
	s.FormatOptions = v
	return s
}

func (s *PipelineOssSource) SetRegion(v string) *PipelineOssSource {
	s.Region = &v
	return s
}

func (s *PipelineOssSource) SetRoleArn(v string) *PipelineOssSource {
	s.RoleArn = &v
	return s
}

func (s *PipelineOssSource) SetUri(v string) *PipelineOssSource {
	s.Uri = &v
	return s
}

func (s *PipelineOssSource) Validate() error {
	return dara.Validate(s)
}

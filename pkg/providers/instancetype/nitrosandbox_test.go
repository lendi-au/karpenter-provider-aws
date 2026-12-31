/*
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package instancetype

import (
	"testing"

	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/aws/karpenter-provider-aws/pkg/apis/v1"
)

func TestNitroSandboxSlots(t *testing.T) {
	for _, tt := range []struct {
		name, annotation string
		enabled          bool
		support          ec2types.NitroEnclavesSupport
		want             int64
	}{
		{"configured", `{"m8i.2xlarge":20}`, true, ec2types.NitroEnclavesSupportSupported, 20},
		{"no opt-in", "", true, ec2types.NitroEnclavesSupportSupported, 0},
		{"disabled", `{"m8i.2xlarge":20}`, false, ec2types.NitroEnclavesSupportSupported, 0},
		{"unsupported", `{"m8i.2xlarge":20}`, true, ec2types.NitroEnclavesSupportUnsupported, 0},
		{"unmeasured", `{"m8i.4xlarge":40}`, true, ec2types.NitroEnclavesSupportSupported, 0},
		{"malformed", `{"m8i.2xlarge":"20"}`, true, ec2types.NitroEnclavesSupportSupported, 0},
		{"invalid count", `{"m8i.2xlarge":897}`, true, ec2types.NitroEnclavesSupportSupported, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			nc := &v1.EC2NodeClass{
				ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{nitroSandboxSlotsAnnotation: tt.annotation}},
				Spec:       v1.EC2NodeClassSpec{EnclaveOptions: &v1.EnclaveOptions{Enabled: tt.enabled}},
			}
			info := ec2types.InstanceTypeInfo{InstanceType: "m8i.2xlarge", NitroEnclavesSupport: tt.support}
			if got := nitroSandboxSlots(nc, info); got != tt.want {
				t.Fatalf("slots = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestNitroSandboxCapacityCacheIsolation(t *testing.T) {
	r := NewDefaultResolver("ap-southeast-2", nil)
	ordinary := &v1.EC2NodeClass{}
	sandbox := ordinary.DeepCopy()
	sandbox.Spec.EnclaveOptions = &v1.EnclaveOptions{Enabled: true}
	sandbox.SetAnnotations(map[string]string{nitroSandboxSlotsAnnotation: `{"m8i.2xlarge":20}`})
	updated := sandbox.DeepCopy()
	updated.SetAnnotations(map[string]string{nitroSandboxSlotsAnnotation: `{"m8i.2xlarge":21}`})
	if r.CacheKey(ordinary) == r.CacheKey(sandbox) || r.CacheKey(sandbox) == r.CacheKey(updated) {
		t.Fatal("NodeClasses with different sandbox capacity must not share instance type cache entries")
	}
}

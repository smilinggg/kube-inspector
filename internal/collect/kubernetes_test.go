package collect

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestFakePodList(t *testing.T) {
	// 1. 创建模拟客户端，预先放入一个 Pod
	client := fake.NewClientset(&corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "nginx",
			Namespace: "default",
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
		},
	})

	// 2. 查询 default 命名空间
	list, err := client.CoreV1().Pods("default").List(
		context.Background(),
		metav1.ListOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}

	// 3. 调用你已经写好的转换函数
	pods := toModelPods(list.Items)

	// 4. 检查结果
	if len(pods) != 1 {
		t.Fatalf("got %d pods, want 1", len(pods))
	}

	pod := pods[0]
	if pod.Metadata.Name != "nginx" ||
		pod.Metadata.Namespace != "default" ||
		pod.Status.Phase != "Running" {
		t.Fatalf("unexpected pod: %+v", pod)
	}

	t.Logf("%s/%s phase=%s",
		pod.Metadata.Namespace,
		pod.Metadata.Name,
		pod.Status.Phase,
	)
}

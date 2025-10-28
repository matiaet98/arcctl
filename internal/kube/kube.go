package kube

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/portforward"
	"k8s.io/client-go/transport/spdy"
)

type Kube struct {
	stopCh  []chan struct{}
	clients map[string]kubecfg
}

type kubecfg struct {
	client *kubernetes.Clientset
	config *rest.Config
}

func NewK8s(kubeconfigPath string, kubectx []string) (*Kube, error) {
	k := Kube{}
	k.stopCh = make([]chan struct{}, 0)
	k.clients = make(map[string]kubecfg)
	for _, val := range kubectx {
		if _, ok := k.clients[val]; !ok {
			cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
				&clientcmd.ClientConfigLoadingRules{ExplicitPath: kubeconfigPath},
				&clientcmd.ConfigOverrides{
					CurrentContext: val,
				}).ClientConfig()
			if err != nil {
				return &k, err
			}
			vv, err := kubernetes.NewForConfig(cfg)
			if err != nil {
				return &k, err
			}
			k.clients[val] = kubecfg{
				client: vv,
				config: cfg,
			}
		}
	}
	return &k, nil
}

func (k *Kube) StopPortForwards() {
	for _, ch := range k.stopCh {
		close(ch)
	}
}

func (k *Kube) GetPods(kubectx string, namespace string, selector string) ([]string, error) {
	names := []string{}
	list, err := k.clients[kubectx].client.CoreV1().Pods(namespace).List(context.Background(), metav1.ListOptions{
		LabelSelector: selector,
	})
	if err != nil {
		return names, err
	}
	for _, pod := range list.Items {
		if pod.Status.Phase == corev1.PodRunning {
			for _, cond := range pod.Status.Conditions {
				if cond.Type == corev1.PodReady && cond.Status == corev1.ConditionTrue {
					names = append(names, pod.Name)
					break
				}
			}
		}
	}
	return names, nil
}

func (k *Kube) pickPod(kubectx, namespace, selector string) (string, error) {
	pods, err := k.GetPods(kubectx, namespace, selector)
	if err != nil {
		return "", err
	}
	if len(pods) == 0 {
		return "", fmt.Errorf("no running/ready pods for selector: %s", selector)
	}
	// pick a random pod to spread load / avoid sticky failures
	return pods[rand.Intn(len(pods))], nil
}

func (k *Kube) StartPortForward(ctx context.Context, kubectx, namespace, selector, localPort, podPort string) error {
	// single stop channel per PF lifecycle
	stopCh := make(chan struct{})
	k.stopCh = append(k.stopCh, stopCh)

	// channel to notify initial readiness exactly once
	readyOnce := make(chan struct{})

	// supervise in background so we can auto-reconnect
	go func() {
		defer func() {
			// ensure stop when context ends
			<-ctx.Done()
			close(stopCh)
		}()

		base := time.Second
		max := 30 * time.Second

		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			podName, err := k.pickPod(kubectx, namespace, selector)
			if err != nil {
				backoff := base + time.Duration(rand.Int63n(int64(base)))
				if backoff > max {
					backoff = max
				}
				// If we haven't reported ready yet, do not block forever; just wait and retry
				timer := time.NewTimer(backoff)
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-timer.C:
				}
				// increase backoff gradually
				if base < max {
					base *= 2
					if base > max {
						base = max
					}
				}
				continue
			}

			// reset backoff after successful pod pick
			base = time.Second

			// per-attempt ready channel; ForwardPorts closes when tunnel ends
			attemptReady := make(chan struct{})

			// build a fresh forwarder bound to the current pod
			fw, err := k.getForwarder(kubectx, namespace, podName, localPort, podPort, stopCh, attemptReady)
			if err != nil {
				// transient errors like local port already in use or SPDY issues -> retry with backoff
				if !isRetryable(err) {
					// if we haven't signaled readiness yet, we can't hide a hard error
					if !isClosed(readyOnce) {
						// propagate by closing readyOnce and letting StartPortForward return error below
						close(readyOnce)
					}
				}
				sleepWithBackoff(ctx, &base, max)
				continue
			}

			// notify initial readiness once the forwarder is up
			go func() {
				select {
				case <-attemptReady:
					select {
					case <-readyOnce:
					default:
						close(readyOnce)
					}
				case <-ctx.Done():
				}
			}()

			// run blocking; returns on error or stop
			err = fw.ForwardPorts()

			// if context ended, we're done
			if ctx.Err() != nil {
				return
			}

			// lost connection or forward terminated -> retry
			// brief backoff to avoid hot-looping, then try a (possibly different) pod
			sleepWithBackoff(ctx, &base, max)
		}
	}()

	// wait until context canceled, first ready, or early hard error
	select {
	case <-ctx.Done():
		return fmt.Errorf("port forward cancelled by context")
	case <-readyOnce:
		return nil
	}
}

func (k *Kube) getForwarder(kubectx, namespace, podName, localPort, podPort string, stopChan <-chan struct{}, readyChan chan struct{}) (*portforward.PortForwarder, error) {
	reqURL := k.clients[kubectx].client.CoreV1().
		RESTClient().
		Post().
		Namespace(namespace).
		Resource("pods").
		Name(podName).
		SubResource("portforward").
		URL()

	transport, upgrader, err := spdy.RoundTripperFor(k.clients[kubectx].config)
	if err != nil {
		return nil, err
	}
	dialer := spdy.NewDialer(upgrader, &http.Client{Transport: transport}, http.MethodPost, reqURL)
	fw, err := portforward.NewOnAddresses(dialer, []string{"0.0.0.0"}, []string{fmt.Sprintf("%s:%s", localPort, podPort)}, stopChan, readyChan, io.Discard, os.Stdout)
	if err != nil {
		return nil, err
	}
	return fw, nil
}

func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	// Known transient errors to retry on
	if errors.Is(err, portforward.ErrLostConnectionToPod) {
		return true
	}
	// string matching fallbacks
	s := err.Error()
	if strings.Contains(s, "connection reset by peer") ||
		strings.Contains(s, "i/o timeout") ||
		strings.Contains(s, "TLS handshake timeout") ||
		strings.Contains(s, "EOF") ||
		strings.Contains(s, "already in use") ||
		strings.Contains(s, "dial tcp") {
		return true
	}
	return false
}

func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func sleepWithBackoff(ctx context.Context, base *time.Duration, max time.Duration) {
	// jittered backoff
	d := *base + time.Duration(rand.Int63n(int64(*base)))
	if d > max {
		d = max
	}
	t := time.NewTimer(d)
	select {
	case <-ctx.Done():
		t.Stop()
	case <-t.C:
	}
	if *base < max {
		*base *= 2
		if *base > max {
			*base = max
		}
	}
}

// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/highfivelabs/krm-rest-runtime/descriptor"
	"github.com/highfivelabs/krm-rest-runtime/reconciler"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// Atlas answers a query shape only while it is rejected, 404 otherwise. The
// object rejects it once, again when someone lets it run, and lets it run when
// it is deleted.
func TestQueryShapeIsRejectedWhileTheObjectIsThere(t *testing.T) {
	const path = "/api/atlas/v2/groups/g1/clusters/c1/queryShapes/abc"
	rejected, writes := false, []string(nil)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == tokenPath:
			_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
			return
		case r.URL.Path != path:
			t.Errorf("unexpected call: %s %s", r.Method, r.URL.Path)
		case r.Method == http.MethodPatch:
			body, _ := io.ReadAll(r.Body)
			writes = append(writes, string(body))
			rejected = string(body) == `{"status":"REJECTED"}`
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(append(body[:len(body)-1], `,"queryShapeHash":"abc"}`...))
			return
		case rejected:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"status":"REJECTED","queryShapeHash":"abc"}`))
			return
		}
		http.Error(w, `{"error":404,"errorCode":"RESOURCE_NOT_FOUND"}`, http.StatusNotFound)
	}))
	defer srv.Close()

	f, err := descriptor.Parse(Types)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(f.Kinds, func(k descriptor.Kind) bool { return k.Kind == "ClusterRejectedQueryShape" })
	k := &f.Kinds[i]
	obj := &unstructured.Unstructured{Object: map[string]any{"spec": map[string]any{"groupId": "g1", "clusterName": "c1", "queryShapeHash": "abc"}}}
	obj.SetGroupVersionKind(k.GVK())
	obj.SetName("sample")
	obj.SetNamespace("default")
	conn := &unstructured.Unstructured{Object: map[string]any{
		"spec": map[string]any{"baseURL": srv.URL, "secretRef": map[string]any{"name": "atlas"}},
	}}
	conn.SetGroupVersionKind(f.ConnectionGVK())
	conn.SetName("default")
	conn.SetNamespace("default")
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "atlas", Namespace: "default"},
		Data:       map[string][]byte{"clientId": []byte("id"), "clientSecret": []byte("test")},
	}
	kube := fake.NewClientBuilder().WithObjects(obj, conn, secret).WithStatusSubresource(obj).Build()
	r := &reconciler.Reconciler{Client: kube, Kind: k, Vendor: Vendor, Connection: f.ConnectionGVK()}
	reconcile := func(when string, want ...string) {
		t.Helper()
		writes = nil
		if _, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(obj)}); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(writes, want) {
			t.Fatalf("%s: Atlas got %q, want %q", when, writes, want)
		}
	}
	reconcile("first sync", `{"status":"REJECTED"}`)
	reconcile("second sync")
	rejected = false
	reconcile("let run in Atlas", `{"status":"REJECTED"}`)
	if err := kube.Delete(t.Context(), obj); err != nil {
		t.Fatal(err)
	}
	reconcile("object deleted", `{"status":"UNREJECTED"}`)
	if rejected {
		t.Fatal("still rejected")
	}
}

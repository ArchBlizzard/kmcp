/*
Copyright 2025.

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

package controller

import (
	"context"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	kagentdevv1alpha1 "github.com/kagent-dev/kmcp/api/v1alpha1"
)

var _ = ginkgo.Describe("MCPServer Controller", func() {
	ginkgo.Context("When reconciling a resource", func() {
		const resourceName = "test-resource"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: "default", // TODO(user):Modify as needed
		}

		ginkgo.BeforeEach(func() {
			ginkgo.By("creating test MCPServer resource")
			
			// First check if resource exists and is being deleted
			existingResource := &kagentdevv1alpha1.MCPServer{}
			err := k8sClient.Get(ctx, typeNamespacedName, existingResource)
			if err == nil {
				// Resource exists, remove finalizers and wait for deletion
				existingResource.Finalizers = []string{}
				_ = k8sClient.Update(ctx, existingResource)
				_ = k8sClient.Delete(ctx, existingResource)
				
				// Wait for resource to be fully deleted
				gomega.Eventually(func() bool {
					err := k8sClient.Get(ctx, typeNamespacedName, existingResource)
					return errors.IsNotFound(err)
				}, "10s", "100ms").Should(gomega.BeTrue())
			}
			
			// Now create a new resource
			resource := &kagentdevv1alpha1.MCPServer{
				ObjectMeta: metav1.ObjectMeta{
					Name:      resourceName,
					Namespace: "default",
				},
				Spec: kagentdevv1alpha1.MCPServerSpec{
					Deployment: kagentdevv1alpha1.MCPServerDeployment{
						Image: "docker.io/mcp/everything",
						Port:  3000,
						Cmd:   "npx",
						Args:  []string{"-y", "@modelcontextprotocol/server-filesystem", "/"},
					},
					TransportType: "stdio",
				},
			}
			gomega.Expect(k8sClient.Create(ctx, resource)).To(gomega.Succeed())
		})

		ginkgo.AfterEach(func() {
			// TODO(user): Cleanup logic after each test, like removing the resource instance.
			resource := &kagentdevv1alpha1.MCPServer{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())

			ginkgo.By("Cleanup the specific resource instance MCPServer")
			gomega.Expect(k8sClient.Delete(ctx, resource)).To(gomega.Succeed())
		})
		ginkgo.It("should successfully reconcile the resource", func() {
			ginkgo.By("Reconciling the created resource")
			scheme := k8sClient.Scheme()
			err := kagentdevv1alpha1.AddToScheme(scheme)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())

			controllerReconciler := &MCPServerReconciler{
				Client: k8sClient,
				Scheme: scheme,
			}

			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			gomega.Expect(err).NotTo(gomega.HaveOccurred())

		})
	})

	ginkgo.Context("When testing available replicas functionality", func() {
		const testResourceName = "test-replicas-resource"
		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      testResourceName,
			Namespace: "default",
		}

		ginkgo.BeforeEach(func() {
			ginkgo.By("creating test MCPServer resource")
			
			// First check if resource exists and is being deleted
			existingResource := &kagentdevv1alpha1.MCPServer{}
			err := k8sClient.Get(ctx, typeNamespacedName, existingResource)
			if err == nil {
				// Resource exists, remove finalizers and wait for deletion
				existingResource.Finalizers = []string{}
				_ = k8sClient.Update(ctx, existingResource)
				_ = k8sClient.Delete(ctx, existingResource)
				
				// Wait for resource to be fully deleted
				gomega.Eventually(func() bool {
					err := k8sClient.Get(ctx, typeNamespacedName, existingResource)
					return errors.IsNotFound(err)
				}, "10s", "100ms").Should(gomega.BeTrue())
			} else if !errors.IsNotFound(err) {
				// Unexpected error
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
			}
			
			// Now create a new resource
			resource := &kagentdevv1alpha1.MCPServer{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testResourceName,
					Namespace: "default",
				},
				Spec: kagentdevv1alpha1.MCPServerSpec{
					Deployment: kagentdevv1alpha1.MCPServerDeployment{
						Image: "docker.io/mcp/everything",
						Port:  3000,
						Cmd:   "npx",
						Args:  []string{"-y", "@modelcontextprotocol/server-filesystem", "/"},
					},
					TransportType: "stdio",
				},
			}
			gomega.Expect(k8sClient.Create(ctx, resource)).To(gomega.Succeed())
		})

		ginkgo.AfterEach(func() {
			ginkgo.By("cleaning up test resources")
			// Clean up MCPServer
			resource := &kagentdevv1alpha1.MCPServer{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			if err == nil {
				gomega.Expect(k8sClient.Delete(ctx, resource)).To(gomega.Succeed())
			}

			// Clean up deployment
			deployment := &appsv1.Deployment{}
			err = k8sClient.Get(ctx, typeNamespacedName, deployment)
			if err == nil {
				gomega.Expect(k8sClient.Delete(ctx, deployment)).To(gomega.Succeed())
			}
		})

		ginkgo.It("should set Available condition to false when deployment has no available replicas", func() {
			// Setup controller and create deployment
			controllerReconciler := setupController()
			createDeployment(ctx, controllerReconciler, typeNamespacedName)

			// Update deployment status to have no available replicas
			updateDeploymentStatus(ctx, typeNamespacedName, 3, 0, 0)

			// Reconcile and verify Ready condition is false
			reconcileAndVerifyCondition(ctx, controllerReconciler, typeNamespacedName,
				metav1.ConditionFalse,
				string(kagentdevv1alpha1.MCPServerReasonNotAvailable),
				"0/3 replicas available")
		})

		ginkgo.It("should set Available condition to true when deployment has all replicas available", func() {
			// Setup controller and create deployment
			controllerReconciler := setupController()
			createDeployment(ctx, controllerReconciler, typeNamespacedName)

			// Update deployment status to have all replicas available
			updateDeploymentStatus(ctx, typeNamespacedName, 2, 2, 2)

			// Reconcile and verify Ready condition is true
			reconcileAndVerifyCondition(ctx, controllerReconciler, typeNamespacedName,
				metav1.ConditionTrue,
				string(kagentdevv1alpha1.MCPServerReasonAvailable),
				"Deployment is ready and all pods are running")
		})
	})

	ginkgo.Context("When testing MCPServer deletion and creation status", func() {
		const testResourceName = "test-deletion-status"
		ctx := context.Background()
		typeNamespacedName := types.NamespacedName{
			Name:      testResourceName,
			Namespace: "default",
		}

		ginkgo.BeforeEach(func() {
			resource := &kagentdevv1alpha1.MCPServer{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testResourceName,
					Namespace: "default",
					Finalizers: []string{"test.kagent.dev/finalizer"},
				},
				Spec: kagentdevv1alpha1.MCPServerSpec{
					Deployment: kagentdevv1alpha1.MCPServerDeployment{
						Image: "docker.io/mcp/everything",
						Port:  3000,
						Cmd:   "npx",
						Args:  []string{"-y", "@modelcontextprotocol/server-filesystem", "/"},
					},
					TransportType: "stdio",
				},
			}
			gomega.Expect(k8sClient.Create(ctx, resource)).To(gomega.Succeed())
		})

		ginkgo.AfterEach(func() {
			ginkgo.By("cleaning up test resources")
			// Clean up MCPServer
			resource := &kagentdevv1alpha1.MCPServer{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			if err == nil {
				resource.Finalizers = []string{} // Remove any finalizers
				_ = k8sClient.Update(ctx, resource)
				gomega.Expect(k8sClient.Delete(ctx, resource)).To(gomega.Succeed())
				
				// Wait for resource to be deleted
				gomega.Eventually(func() bool {
					err := k8sClient.Get(ctx, typeNamespacedName, resource)
					return errors.IsNotFound(err)
				}, "5s", "100ms").Should(gomega.BeTrue())
			}

			// Clean up deployment
			deployment := &appsv1.Deployment{}
			err = k8sClient.Get(ctx, typeNamespacedName, deployment)
			if err == nil {
				gomega.Expect(k8sClient.Delete(ctx, deployment)).To(gomega.Succeed())
			}
		})

		ginkgo.It("should show Not ready status when pod is being created", func() {
			controllerReconciler := setupController()
			// No deployment created yet, so status should be Not ready
			reconcileAndVerifyCondition(ctx, controllerReconciler, typeNamespacedName,
				metav1.ConditionFalse,
				string(kagentdevv1alpha1.MCPServerReasonNotAvailable),
				"Not ready")
		})

		ginkgo.PIt("should show Deleting status when MCPServer is being deleted", func() {
			controllerReconciler := setupController()
			
			// Get the existing resource
			resource := &kagentdevv1alpha1.MCPServer{}
			gomega.Expect(k8sClient.Get(ctx, typeNamespacedName, resource)).To(gomega.Succeed())
			
			// Delete the resource (this sets the deletionTimestamp)
			gomega.Expect(k8sClient.Delete(ctx, resource)).To(gomega.Succeed())
			
			// Re-fetch to verify deletionTimestamp is set
			gomega.Expect(k8sClient.Get(ctx, typeNamespacedName, resource)).To(gomega.Succeed())
			gomega.Expect(resource.ObjectMeta.DeletionTimestamp).NotTo(gomega.BeNil())
			
			// Run the reconciler
			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			
			// Check the status - using Eventually to handle timing issues
			gomega.Eventually(func() (bool, error) {
				updatedResource := &kagentdevv1alpha1.MCPServer{}
				err := k8sClient.Get(ctx, typeNamespacedName, updatedResource)
				if err != nil {
					if errors.IsNotFound(err) {
						return false, nil // Resource might already be deleted
					}
					return false, err
				}
				
				// Check if the Ready condition shows it's being deleted
				condition := getCondition(updatedResource.Status.Conditions, string(kagentdevv1alpha1.MCPServerConditionReady))
				ginkgo.GinkgoWriter.Printf("DeletionTimestamp: %v, Conditions: %+v\n", 
    			updatedResource.DeletionTimestamp, updatedResource.Status.Conditions)

				if condition == nil {
					return false, nil
				}
				
				return condition.Status == metav1.ConditionFalse && 
					condition.Reason == string(kagentdevv1alpha1.MCPServerReasonNotAvailable), nil
			}, "3s", "100ms").Should(gomega.BeTrue(), "Resource should have NotAvailable status when being deleted")
		})
	})

})

// Helper functions to reduce code duplication

func setupController() *MCPServerReconciler {
	scheme := k8sClient.Scheme()
	err := kagentdevv1alpha1.AddToScheme(scheme)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())

	return &MCPServerReconciler{
		Client: k8sClient,
		Scheme: scheme,
	}
}

func createDeployment(ctx context.Context, controllerReconciler *MCPServerReconciler,
	typeNamespacedName types.NamespacedName) {
	ginkgo.By("reconciling to create deployment")
	_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
		NamespacedName: typeNamespacedName,
	})
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
}

func updateDeploymentStatus(ctx context.Context, typeNamespacedName types.NamespacedName,
	replicas, availableReplicas, readyReplicas int32) {
	ginkgo.By("updating deployment status")
	deployment := &appsv1.Deployment{}
	gomega.Expect(k8sClient.Get(ctx, typeNamespacedName, deployment)).To(gomega.Succeed())

	deployment.Status = appsv1.DeploymentStatus{
		Replicas:          replicas,
		AvailableReplicas: availableReplicas,
		ReadyReplicas:     readyReplicas,
	}
	gomega.Expect(k8sClient.Status().Update(ctx, deployment)).To(gomega.Succeed())
}

func reconcileAndVerifyCondition(ctx context.Context, controllerReconciler *MCPServerReconciler,
	typeNamespacedName types.NamespacedName, expectedStatus metav1.ConditionStatus,
	expectedReason, expectedMessageSubstring string) {
	ginkgo.By("reconciling again to check ready condition")
	_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
		NamespacedName: typeNamespacedName,
	})
	gomega.Expect(err).NotTo(gomega.HaveOccurred())

	ginkgo.By("verifying Ready condition")
	updatedMCPServer := &kagentdevv1alpha1.MCPServer{}
	gomega.Expect(k8sClient.Get(ctx, typeNamespacedName, updatedMCPServer)).To(gomega.Succeed())

	var readyCondition *metav1.Condition
	for _, condition := range updatedMCPServer.Status.Conditions {
		if condition.Type == string(kagentdevv1alpha1.MCPServerConditionReady) {
			readyCondition = &condition
			break
		}
	}
	gomega.Expect(readyCondition).NotTo(gomega.BeNil())
	gomega.Expect(readyCondition.Status).To(gomega.Equal(expectedStatus))
	gomega.Expect(readyCondition.Reason).To(gomega.Equal(expectedReason))
	gomega.Expect(readyCondition.Message).To(gomega.ContainSubstring(expectedMessageSubstring))
}

func getCondition(conditions []metav1.Condition, condType string) *metav1.Condition {
    for i := range conditions {
        if conditions[i].Type == condType {
            return &conditions[i]
        }
    }
    return nil
}

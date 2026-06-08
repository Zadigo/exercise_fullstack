from django.test import TestCase
from django.urls import reverse


class TestGrpc(TestCase):
    def test_call_grpc(self):
        response = self.client.get('/grpc/products/call-grpc/')
        self.assertEqual(response.status_code, 200)
        self.assertIn('message', response.json())

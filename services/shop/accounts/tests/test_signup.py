from django.test import TestCase
from django.urls import reverse


class TestSignup(TestCase):
    def test_signup(self):
        response = self.client.post(
            reverse('accounts:signup'),
            data={
                'username': 'testuser',
                'email': 'testuser@example.com',
                'password': 'testpassword',
                'password_confirm': 'testpassword'
            },
            json=True,
            content_type='application/json'
        )
        self.assertEqual(response.status_code, 201)

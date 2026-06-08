from django.test import TestCase
from django.urls import reverse
from faker import Faker

faker = Faker()


class TestUserGrpcView(TestCase):
    def test_user_creation(self):
        response = self.client.post(
            reverse('products:create-user'),
            data={
                'username': faker.user_name(),
                'email': faker.email(),
                'password': '1236549'
            },
            format='json',
            content_type='application/json'
        )

        self.assertEqual(response.status_code, 201)

    def test_user_creation_with_existing_user(self):
        email = faker.email()

        self.client.post(
            reverse('products:create-user'),
            data={
                'username': 'test-user',
                'email': email,
                'password': '1236549'
            },
            format='json',
            content_type='application/json'
        )

        response = self.client.post(
            reverse('products:create-user'),
            data={
                'username': 'test-user',
                'email': email,
                'password': '1236549'
            },
            format='json',
            content_type='application/json'
        )

        self.assertEqual(response.status_code, 500)

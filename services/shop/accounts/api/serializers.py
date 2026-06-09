from rest_framework import serializers
from django.contrib.auth import get_user_model
from django.contrib.auth.password_validation import validate_password
from django.db import IntegrityError
from django.utils.crypto import get_random_string


class SignupSerializer(serializers.Serializer):
    username = serializers.CharField(
        max_length=150,
        required=False
    )
    email = serializers.EmailField(
        max_length=254,
        required=True,
    )
    password = serializers.CharField(
        write_only=True,
        required=True
    )
    password_confirm = serializers.CharField(
        write_only=True,
        required=True
    )

    def validate_username(self, value):
        if len(value) < 3:
            raise serializers.ValidationError(
                "Username must be at least 3 characters long.")
        return value

    def create(self, data: dict[str, str]):
        if data['password'] != data['password_confirm']:
            raise serializers.ValidationError("Passwords do not match.")

        validate_password(data['password'])

        username = data.get('username', None)
        if username is None:
            username = f"user_{get_random_string(8)}"

        try:
            user = get_user_model().objects.create_user(
                username=username,
                email=data['email'],
                password=data['password']
            )
        except IntegrityError:
            raise serializers.ValidationError(
                "User with this username already exists.")
        except Exception as e:
            raise serializers.ValidationError(str(e))

        # Logic so that the user can activate their account via email can be added here

        return user

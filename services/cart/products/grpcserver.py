from products.protos import auth_pb2_grpc, auth_pb2
from django.contrib.auth import get_user_model
import grpc
import time
import os
import sys
import django
import pathlib
from concurrent import futures
from grpc._server import _Context

GRPC_SERVER_DIR = pathlib.Path(__file__).parent.absolute()

sys.path.append(str(GRPC_SERVER_DIR))

os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'cart.settings')
django.setup()

proto_generated_dir = GRPC_SERVER_DIR.joinpath('protos')

sys.path.append(str(proto_generated_dir))


class AuthServiceServicer(auth_pb2_grpc.AuthServiceServicer):
    def GetMessage(self, request, context: _Context):
        response = auth_pb2.MessageResponse()
        response.message = f"Hello, {request.name}!"
        return response

    def CreateUser(self, request, context: _Context):
        if not request.username or not request.email or not request.password:
            return auth_pb2.CreateUserResponse(success=False, message="Invalid input")

        user_model = get_user_model()
        qs = user_model.objects.filter(email=request.email)
        if qs.exists():
            return auth_pb2.CreateUserResponse(success=False, message="Email already exists")

        user_model.objects.create_user(
            email=request.email,
            username=request.username,
            password=request.password
        )

        print(f"Created user: {request.username}, {request.email}")
        return auth_pb2.CreateUserResponse(success=True, message='User created successfully!')


def serve():
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=10))

    auth_pb2_grpc.add_AuthServiceServicer_to_server(
        AuthServiceServicer(),
        server
    )

    # user_pb2_grpc.add_UserServiceServicer_to_server(UserServicer(), server)
    server.add_insecure_port('[::]:50051')
    print("Server started on port 50051...")

    server.start()

    try:
        while True:
            time.sleep(60 * 60 * 24)
    except KeyboardInterrupt:
        server.stop(0)


if __name__ == '__main__':
    try:
        serve()
    except Exception as e:
        print(f"Server error: {str(e)}")
    except KeyboardInterrupt:
        print("Server stopped by user")

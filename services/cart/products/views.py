import grpc
import json
from grpc import RpcError
from django.views.decorators.csrf import csrf_exempt
from django.views.decorators.http import require_http_methods
from django.http import JsonResponse
from django.http.request import HttpRequest
from products.protos import auth_pb2_grpc, auth_pb2
import logging

logger = logging.getLogger('grpc')


def call_grpc(request: HttpRequest):
    with grpc.insecure_channel('localhost:50051') as channel:
        stub = auth_pb2_grpc.AuthServiceStub(channel)
        request_message = auth_pb2.MessageRequest(name="John Doe")
        response = stub.GetMessage(request_message)

    return JsonResponse({'message': response.message})


def handle_grpc_error(error: RpcError) -> JsonResponse:
    """Handles gRPC errors and returns a user-friendly JSON response."""
    logger.error(
        f"gRPC error occurred: {error.details()} (code: {error.code()})"
    )

    status_code = error.code()
    details = error.details()

    error_messages = {
        grpc.StatusCode.UNAVAILABLE: "Service is unavailable. Please try again later.",
        grpc.StatusCode.DEADLINE_EXCEEDED: "Request timed out. Please try again.",
        grpc.StatusCode.INVALID_ARGUMENT: "Invalid input provided.",
        grpc.StatusCode.NOT_FOUND: "Requested resource was not found.",
        grpc.StatusCode.ALREADY_EXISTS: "Resource already exists.",
        grpc.StatusCode.PERMISSION_DENIED: "You do not have permission to perform this action.",
        grpc.StatusCode.UNAUTHENTICATED: "Authentication failed. Please log in again.",
        grpc.StatusCode.RESOURCE_EXHAUSTED: "Too many requests. Please slow down.",
        grpc.StatusCode.INTERNAL: "An internal server error occurred. Please try again later.",
        grpc.StatusCode.UNKNOWN: "An unknown error occurred.",
    }

    # Get user-friendly error message or fallback to default
    default_message = "An error occurred while processing your request."
    user_message = error_messages.get(status_code, default_message)
    return JsonResponse({'success': False, 'error': user_message, 'details': details}, status=500)


@csrf_exempt
@require_http_methods(['POST'])
def create_user(request: HttpRequest) -> JsonResponse:
    try:
        data: dict[str, str] = json.loads(request.body.decode('utf-8'))
    except Exception as e:
        return JsonResponse({'success': False, 'message': f'Invalid JSON: {str(e)}'}, status=400)
    else:
        username = data.get('username')
        email = data.get('email')
        password = data.get('password')

        if not all([username, email, password]):
            return JsonResponse({
                'success': False,
                'message': 'Missing required fields'
            }, status=400)

    logger.info("I am here")

    try:
        with grpc.insecure_channel('localhost:50051') as channel:
            print("gRPC receive")

            stub = auth_pb2_grpc.AuthServiceStub(channel)

            # Example user data
            user_request = auth_pb2.CreateUserRequest(
                username=username,
                email=email,
                password=password

            )
            grpc_response = stub.CreateUser(user_request, timeout=10)
            print("gRPC receive", grpc_response)
    except grpc.RpcError as e:
        return handle_grpc_error(e)
    except Exception as e:
        return JsonResponse({
            'success': False,
            'message': f'Server error: {str(e)}'
        }, status=500)

    return JsonResponse({
        'success': grpc_response.success,
        'message': grpc_response.message
    }, status=201 if grpc_response.success else 400)

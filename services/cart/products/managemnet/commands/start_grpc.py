from django.core.management.base import BaseCommand
import subprocess
import sys


class Command(BaseCommand):
    help = 'Start the gRPC server'

    def handle(self, *args, **kwargs):
        try:
            subprocess.run(
                [
                    sys.executable,
                    'cart/grpcserver.py'
                ],
                check=True
            )
        except subprocess.CalledProcessError as e:
            self.stderr.write(
                self.style.ERROR(
                    f"Error starting gRPC server: {e}"
                )
            )

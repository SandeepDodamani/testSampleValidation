import boto3

sqs = boto3.client("sqs")
resource = boto3.resource("sqs")

def poll_client():
    return sqs.receive_message(QueueUrl="https://sqs.us-east-1.amazonaws.com/123456789012/orders")

def poll_resource():
    queue = resource.get_queue_by_name(QueueName="invoices")
    return queue.receive_messages(MaxNumberOfMessages=5)

def poll_unknown(url):
    return sqs.receive_message(QueueUrl=url)

class Poller:
    def run(self):
        sqs.receive_message(QueueUrl="https://sqs.us-east-1.amazonaws.com/123456789012/method-queue")

poll_lambda = lambda: sqs.receive_message(QueueUrl="https://sqs.us-east-1.amazonaws.com/123456789012/lambda-queue")

# file level
file_level = sqs.receive_message(QueueUrl="https://sqs.us-east-1.amazonaws.com/123456789012/file-level-queue")

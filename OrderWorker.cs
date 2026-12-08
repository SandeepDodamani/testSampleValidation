using System;
using System.Threading;
using System.Threading.Tasks;
using Amazon.SQS;
using Amazon.SQS.Model;
using Microsoft.Extensions.Hosting;

namespace QaPull
{
    public class OrderWorker : BackgroundService
    {
        private const string QueueUrl = "https://sqs.us-east-1.amazonaws.com/123456789012/orders";
        private readonly IAmazonSQS _sqs;

        public OrderWorker(IAmazonSQS sqs) { _sqs = sqs; }

        protected override async Task ExecuteAsync(CancellationToken ct)
        {
            while (!ct.IsCancellationRequested)
            {
                var resp = await _sqs.ReceiveMessageAsync(QueueUrl, ct);
            }
        }

        public void SyncPoll()
        {
            var r = _sqs.ReceiveMessage("https://sqs.us-east-1.amazonaws.com/123456789012/invoices");
        }

        public void LambdaPoll()
        {
            Func<Task> poll = async () => {
                await _sqs.ReceiveMessageAsync("https://sqs.us-east-1.amazonaws.com/123456789012/refunds");
            };
        }

        public async Task UnknownQueue(string dynamicUrl)
        {
            await _sqs.ReceiveMessageAsync(dynamicUrl);
        }
    }
}

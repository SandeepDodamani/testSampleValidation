Imports Amazon.SQS

Public Class VbWorker
    Private ReadOnly _sqs As IAmazonSQS

    Public Sub Poll()
        Dim r = _sqs.ReceiveMessage("https://sqs.us-east-1.amazonaws.com/123456789012/vbqueue")
    End Sub

    Public Async Function PollAsync() As Task
        Dim r = Await _sqs.ReceiveMessageAsync("https://sqs.us-east-1.amazonaws.com/123456789012/vbqueue2")
    End Function
End Class

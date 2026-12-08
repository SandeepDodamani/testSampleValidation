import io.awspring.cloud.sqs.annotation.SqsListener;

public class SqsPush {
    @SqsListener("push-queue")
    public void onMessage(String body) {}
}

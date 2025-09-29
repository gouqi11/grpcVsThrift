namespace go echo

struct EchoRequest {
    1: string message
    2: i32 count
}

struct EchoResponse {
    1: string message
    2: i32 processed_count
}

service EchoService {
    EchoResponse Echo(1: EchoRequest request)
    EchoResponse StreamEcho(1: EchoRequest request)
}
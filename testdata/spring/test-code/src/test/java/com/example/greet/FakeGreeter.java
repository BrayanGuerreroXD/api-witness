package com.example.greet;

public class FakeGreeter implements Greeter {

    @Override
    public String greet() {
        return "fake";
    }
}

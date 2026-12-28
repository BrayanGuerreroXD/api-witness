package com.example.greet;

public class FakeAuditor implements Auditor {

    @Override
    public void record() {
        throw new IllegalStateException();
    }
}

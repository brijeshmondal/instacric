package com.instacric.backend;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.web.reactive.config.EnableWebFlux;

@SpringBootApplication
@EnableWebFlux
public class InstaCricBackendApplication {

    public static void main(String[] args) {
        SpringApplication.run(InstaCricBackendApplication.class, args);
    }
}

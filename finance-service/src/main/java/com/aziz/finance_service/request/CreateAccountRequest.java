package com.aziz.finance_service.request;

import jakarta.persistence.Column;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotEmpty;
import jakarta.validation.constraints.NotNull;
import lombok.Getter;
import lombok.Setter;

import java.math.BigDecimal;

@Getter
@Setter
public class CreateAccountRequest {
    @NotNull
    @NotEmpty
    @NotBlank
    private String name;

    @Min(value = 0)
    private BigDecimal currentBalance;

    //ASSET, LIABILITY
    @NotNull
    @NotEmpty
    @NotBlank
    private String type;
}

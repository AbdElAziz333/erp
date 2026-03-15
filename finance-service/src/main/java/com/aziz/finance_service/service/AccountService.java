package com.aziz.finance_service.service;

import com.aziz.finance_service.dto.AccountDto;
import com.aziz.finance_service.model.Account;
import com.aziz.finance_service.request.CreateAccountRequest;
import com.aziz.finance_service.util.ApiResult;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

@Service
@RequiredArgsConstructor
public class AccountService {
    public ApiResult<AccountDto> addAccount(CreateAccountRequest request) {

        return null;
    }
}

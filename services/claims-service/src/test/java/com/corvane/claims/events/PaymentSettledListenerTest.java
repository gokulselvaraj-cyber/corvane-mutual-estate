package com.corvane.claims.events;

import com.corvane.claims.domain.Claim;
import com.corvane.claims.domain.ClaimStatus;
import com.corvane.claims.repository.ClaimRepository;
import org.junit.jupiter.api.Test;

import java.math.BigDecimal;
import java.util.Optional;
import java.util.UUID;

import static org.assertj.core.api.Assertions.assertThat;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

class PaymentSettledListenerTest {

    private final ClaimRepository claims = mock(ClaimRepository.class);
    private final PaymentSettledListener listener = new PaymentSettledListener(claims);

    private ClaimEvents.PaymentSettled settled(UUID id, String amount) {
        return new ClaimEvents.PaymentSettled(id.toString(), "po_7781", amount, "GBP", "2026-11-20T10:15:00Z");
    }

    @Test
    void settledPayoutMarksTheClaimPaid() {
        UUID id = UUID.randomUUID();
        Claim claim = Claim.newClaim("CLM-000000001", "MTR-00012345", "MTR");
        when(claims.findById(id)).thenReturn(Optional.of(claim));

        listener.onSettled(settled(id, "1840.55"));

        assertThat(claim.getStatus()).isEqualTo(ClaimStatus.PAID);
        assertThat(claim.getPaidAmount()).isEqualByComparingTo(new BigDecimal("1840.55"));
        verify(claims).save(claim);
    }

    @Test
    void unknownClaimIsIgnored() {
        UUID id = UUID.randomUUID();
        when(claims.findById(id)).thenReturn(Optional.empty());

        listener.onSettled(settled(id, "100.00"));

        verify(claims, never()).save(any());
    }
}

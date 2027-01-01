package Countdown {
    private import ScalarValues::*;
    part def User;
    port def Alarm {
        out attribute ringing : Boolean;
    }
    part def Timer {
        port alert : Alarm;
    }
    part timer : Timer;
    concern def <N1> NoticeExpiry {
        doc /* The user needs one alert when the countdown expires. */
        subject clock : Timer;
        stakeholder listener : User;
    }
    use case def <UC01> TimeAnActivity {
        doc /* A user starts the timer. It counts down on successive ticks.
               Reaching zero alerts the user. Further ticks leave it silent. */
        subject clock : Timer;
        actor listener : User;
    }
    requirement <'R-01'> alertOnce {
        doc /* Only a transition from one tick remaining to zero emits an alert. */
        subject clock : Timer;
    }
    action def Tick {
        in attribute ticks : Integer;
        out attribute left : Integer;
        out attribute ring : Boolean;
        first start;
        then action update {
            assign left := if ticks > 0 ? ticks - 1 else 0;
            assign ring := ticks == 1;
        } then done;
    }
    action exercise {
        out attribute beforeExpiry : Boolean;
        out attribute atExpiry : Boolean;
        out attribute afterExpiry : Boolean;
        out attribute remaining : Integer;
        first start;
        then action firstTick : Tick { in attribute :>> ticks = 2; }
        then action secondTick : Tick { in attribute :>> ticks = firstTick.left; }
        then action thirdTick : Tick { in attribute :>> ticks = secondTick.left; }
        then action report {
            assign beforeExpiry := firstTick.ring;
            assign atExpiry := secondTick.ring;
            assign afterExpiry := thirdTick.ring;
            assign remaining := thirdTick.left;
        } then done;
    }
    verification def <'VC-01'> VerifyExpiry {
        subject clock : Timer;
        objective {
            doc /* Start at two and observe three ticks. Expect silence,
                   one alert, then silence. The timer must remain at zero. */
            verify alertOnce;
        }
    }
    dependency from TimeAnActivity to NoticeExpiry;
    dependency from alertOnce to TimeAnActivity;
    dependency from Tick to VerifyExpiry;
    assert satisfy alertOnce by timer;
}

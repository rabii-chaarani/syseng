package UC02EarlierRevision {
    package Demo {

        use case def Report {
            objective { doc /* Older report ready. */ }
        }

        use case def Review {
            objective { doc /* Review complete. */ }
        }

        use case def Common {
            objective { doc /* Common data prepared. */ }
        }

        use case def BaseData {
            objective { doc /* Base data loaded. */ }
        }

        use case def OptionA {
            objective { doc /* Option A available. */ }
        }

        use case def OptionB {
            objective { doc /* Option B available. */ }
        }

        use case def CycleStart {
            objective { doc /* Cycle start handled. */ }
        }

        use case def CycleNext {
            objective { doc /* Cycle successor handled. */ }
        }

        use case def DerivedStart {
            objective { doc /* Derived start handled. */ }
        }

        use case def DerivedNext {
            objective { doc /* Derived successor handled. */ }
        }

        use case def IndependentA {
            objective { doc /* Independent A complete. */ }
        }

        use case def IndependentZ {
            objective { doc /* Independent Z complete. */ }
        }

        use case def Unrelated {
            objective { doc /* Unrelated scenario complete. */ }
        }

        action def CompileReport { doc /* Compile the report. */ }
        part def ReportWorker { doc /* Runs the report action. */ }
        port def SharedEndpoint { doc /* One end of the shared interface. */ }
        interface def SharedLink {
            doc /* Shared interface used by report and review. */
            end sourceEnd : SharedEndpoint;
            end targetEnd : ~SharedEndpoint;
        }
        metadata : SysengPlanningMetadata::TaskOutcome about SharedLink {
            :>> outcome = "Both endpoints exchange a conforming response.";
        }
        part def MissingOutcome;

        dependency requiresCommonForReport from Report to Common;
        dependency requiresCommonForReview from Review to Common;
        dependency requiresBaseData from Common to BaseData;
        dependency declaredCycleOutbound from CycleStart to CycleNext;
        dependency declaredCycleReturn from CycleNext to CycleStart;
        dependency declaredDerivedEdge from DerivedStart to DerivedNext;
        dependency reportReferences from Report to CompileReport, ReportWorker, SharedLink,
            SysengUC02Verification::VerifyScenarioTaskDetails;
    }
}

package UC02LaterRevision {
    package Demo {

        use case def Report {
            objective { doc /* Newer report ready. */ }
        }

        use case def Review {
            objective { doc /* Review complete. */ }
        }

        use case def Common {
            objective { doc /* Common data prepared. */ }
        }

        use case def BaseData {
            objective { doc /* Base data loaded. */ }
        }

        use case def OptionA {
            objective { doc /* Option A available. */ }
        }

        use case def OptionB {
            objective { doc /* Option B available. */ }
        }

        use case def CycleStart {
            objective { doc /* Cycle start handled. */ }
        }

        use case def CycleNext {
            objective { doc /* Cycle successor handled. */ }
        }

        use case def DerivedStart {
            objective { doc /* Derived start handled. */ }
        }

        use case def DerivedNext {
            objective { doc /* Derived successor handled. */ }
        }

        use case def IndependentA {
            objective { doc /* Independent A complete. */ }
        }

        use case def IndependentZ {
            objective { doc /* Independent Z complete. */ }
        }

        use case def Unrelated {
            objective { doc /* Unrelated scenario complete. */ }
        }

        action def CompileReport { doc /* Compile the report. */ }
        part def ReportWorker { doc /* Runs the report action. */ }
        port def SharedEndpoint { doc /* One end of the shared interface. */ }
        interface def SharedLink {
            doc /* Shared interface used by report and review. */
            end sourceEnd : SharedEndpoint;
            end targetEnd : ~SharedEndpoint;
        }
        metadata : SysengPlanningMetadata::TaskOutcome about SharedLink {
            :>> outcome = "Both endpoints exchange a conforming response.";
        }

        dependency requiresCommonForReport from Report to Common;
        dependency requiresCommonForReview from Review to Common;
        dependency requiresBaseData from Common to BaseData;
        dependency reportReferences from Report to CompileReport, ReportWorker, SharedLink,
            SysengUC02Verification::VerifyScenarioTaskDetails;
    }
}

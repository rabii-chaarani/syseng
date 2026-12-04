package SysengUC05Requirements {
    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengUC05::GenerateSourceCode;

    requirement <'R-UC05-01'> returnSourceCodeSupportedByTheModel {
        doc /* When the submitted model is readable, the requested target
               language can be used and some files can be generated, Syseng
               shall return all files supported by that model in the requested
               language. Working implementations shall realise the specified
               behaviour for parts with sufficient behaviour and dependency
               details. Where implementation detail is insufficient, Syseng shall
               return the interfaces and stubs the model supports and identify
               what remains to be implemented. */
        subject system : Syseng;

        in attribute modelReadable : Boolean;
        in attribute targetLanguageUsable : Boolean;
        in attribute someFilesCanBeGenerated : Boolean {
            doc /* The submitted model and target language support one
                   or more files, as established from the request inputs. */
        }
        in attribute generatedFilesReturnedToAgent : Boolean;
        in attribute generatedFilesMatchModelAndTargetLanguage : Boolean {
            doc /* The returned files cover all supported outputs for each
                   part in the requested language. Working implementations
                   realise the specified behaviour, and interfaces and
                   stubs reflect the supported declarations. */
        }
        in attribute remainingImplementationIdentified : Boolean {
            doc /* The reply identifies all returned interfaces and stubs
                   that still need implementation. */
        }

        assume constraint applicable {
            modelReadable and targetLanguageUsable and someFilesCanBeGenerated
        }

        require constraint requiredOutcome {
            generatedFilesReturnedToAgent and generatedFilesMatchModelAndTargetLanguage and
                remainingImplementationIdentified
        }
    }

    requirement <'R-UC05-02'> reportModelGapsBlockingCodeGeneration {
        doc /* For a readable model and usable target language, if a gap
               prevents even an interface or stub for a part, Syseng shall
               identify the affected parts and unresolved dependencies and
               mark any returned files as an incomplete result. Whenever
               the inputs support zero files, Syseng shall report what
               blocked generation, including an empty generation scope. */
        subject system : Syseng;

        in attribute modelReadable : Boolean;
        in attribute targetLanguageUsable : Boolean;
        in attribute modelGapBlocksFileGeneration : Boolean {
            doc /* The model lacks the information needed to generate even
                   an interface or stub for an affected part. */
        }
        in attribute someFilesCanBeGenerated : Boolean {
            doc /* The submitted model and target language support one
                   or more files, as established from the request inputs. */
        }
        in attribute affectedPartsAndUnresolvedDependenciesReported : Boolean;
        in attribute generatedFilesReturnedToAgent : Boolean;
        in attribute resultMarkedIncomplete : Boolean;
        in attribute noFilesGenerationBlockerReported : Boolean;

        assume constraint applicable {
            modelReadable and targetLanguageUsable and
                (modelGapBlocksFileGeneration or not someFilesCanBeGenerated)
        }

        require constraint requiredOutcome {
            (not modelGapBlocksFileGeneration or affectedPartsAndUnresolvedDependenciesReported) and
                (if someFilesCanBeGenerated ? generatedFilesReturnedToAgent and resultMarkedIncomplete
                 else not generatedFilesReturnedToAgent and noFilesGenerationBlockerReported)
        }
    }

    requirement <'R-UC05-03'> reportUnusableCodeGenerationInputs {
        doc /* If Syseng cannot read the submitted model or use the requested
               target language, it shall report the blocker to the requesting
               agent. The agent can submit a new request with corrected input. */
        subject system : Syseng;

        in attribute modelReadable : Boolean;
        in attribute targetLanguageUsable : Boolean;
        in attribute generatedFilesReturnedToAgent : Boolean;
        in attribute unusableInputBlockerReported : Boolean;

        assume constraint applicable {
            not modelReadable or not targetLanguageUsable
        }

        require constraint requiredOutcome {
            not generatedFilesReturnedToAgent and unusableInputBlockerReported
        }
    }

    dependency approvedUseCase from returnSourceCodeSupportedByTheModel,
        reportModelGapsBlockingCodeGeneration,
        reportUnusableCodeGenerationInputs
        to GenerateSourceCode;
}

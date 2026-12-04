package SysengUC05Verification {
    doc /* Use controlled tests with expectations established independently
           from the selected inputs and observations for each request. */

    private import SysengSystem::Syseng;
    private import SysengUC05Requirements::*;

    verification def <'VC-UC05-01'> VerifyCompleteSupportedSourceOutput {
        doc /* Use a readable model and a usable target language. Include
               parts with sufficient behaviour and dependencies for working
               implementations and parts with supported interfaces or stubs.
               Establish all supported outputs independently for the fixture.
               Check generated declarations and exercise the specified behaviour
               of the working portions under the fixture's dependencies.

               Replay the complete and stub file branches of
               `check_uc05_workflow.py` for the model response. For each
               applicable approved language, prepare the fixed FeatureGate
               model with a supported behavior and a declared stub.
               Independently prepare the expected file manifest, declaration
               and truth table before generation. Compare exact returned paths,
               bytes and remaining work, then compile and run the supported
               behavior with the pinned backend tools. */
        subject system : Syseng;

        objective {
            doc /* Pass if the agent receives all supported files in the requested
                   language. The implementations realise the specified behaviour,
                   the interfaces and stubs match their modelled declarations,
                   and the result identifies what remains to be implemented. */
            verify returnSourceCodeSupportedByTheModel;
        }
    }

    verification def <'VC-UC05-02'> VerifyPartialAndZeroFileGeneration {
        doc /* Use readable models and a usable target language. In separate
               runs, include one generatable part and one part whose gaps
               prevent even a stub, a model with only blocked parts, and an
               empty generation scope. Establish supported files and the
               affected parts and dependencies independently.

               Run the mixed, fully blocked and empty-scope branches in
               `check_uc05_workflow.py`. Use a supported part, an
               interface-only part and a dependent part with unresolved
               Protocol evidence. Precompute the supported file set for each
               submitted scope and the exact affected parts and dependencies.
               Capture completeness, blockers, files and remaining work for all
               three variants. For a native verdict, read the exact returned
               artifacts and check the pinned backend result. */
        subject system : Syseng;

        objective {
            doc /* Pass if each result blocked by a model gap identifies the
                   expected affected parts and unresolved dependencies,
                   including when the gap prevents all file generation.
                   A mixed result returns exactly the supported files and
                   is marked incomplete. A zero-file result identifies its
                   blocker, including an empty scope where applicable, and
                   contains no generated files. */
            verify reportModelGapsBlockingCodeGeneration;
        }
    }

    verification def <'VC-UC05-03'> VerifyUnusableCodeGenerationInputs {
        doc /* Submit an unreadable model with a usable target language and
               a readable model with an unusable requested language in separate
               runs. Follow each blocked request with corrected inputs
               that support a distinguishable set of generated files.
               Establish the expected files and language independently.

               Use the unreadable-input and unknown-language controls in
               `check_uc05_workflow.py` and repeat each with a corrected
               request. Give each corrected fixture a distinct file manifest,
               including main.rs for the Rust control. Compare the blocker and
               zero-file reply for the rejected input and the exact newly
               requested files and language after correction. Keep the
               simultaneous unreadable and unusable case as a model reporting
               control. */
        subject system : Syseng;

        objective {
            doc /* Pass if each unusable-input reply identifies its current blocker
                   to the agent and contains no generated files. The reply
                   to each corrected request contains the expected files
                   for that request's model and target language. */
            verify reportUnusableCodeGenerationInputs;
        }
    }
}

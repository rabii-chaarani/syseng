package SysengUC05SourceEvidenceInterface {
    private import ScalarValues::*;
    private import SysengWorkflowContracts::BoundModelSelection;

    item def SourceGenerationReceipt {
        doc /* ModelAdapter's projection from the bound entry and its resolved
               model dependencies. Qualified identities are canonical within
               this selection and any explicitly reached imported definitions. */
        item selection : BoundModelSelection;
        item units : SourceGenerationUnit[*];
    }

    item def SourceGenerationUnit {
        doc /* One qualified part or definition to assess for generation. Its
               declaration facts and gaps remain attributable. The provider
               omits any signature it cannot faithfully project and reports
               the declaration and unresolved dependencies as gaps. */
        attribute qualifiedName : String;
        attribute owningNamespaces : String[*] ordered;
        item declarations : SourceDeclaration[*];
        attribute unresolvedDependencies : String[*];
        attribute gaps : String[*];
    }

    item def SourceDeclaration {
        doc /* Qualified declaration and resolved signature from the model.
               An absent body leaves a declaration available for assessment. */
        attribute qualifiedName : String;
        attribute kind : String;
        item inputs : SourceParameter[*] ordered;
        item outputs : SourceParameter[*] ordered;
        item body : SourceExpression[0..1];
        attribute requiredDefinitions : String[*];
    }

    item def SourceParameter {
        doc /* A named parameter and its resolved model or library type.
               Preserve nonnegative bounds, ordering and uniqueness.
               An absent upper bound means unbounded. */
        attribute name : String;
        attribute typeIdentity : String;
        attribute lower : Integer;
        attribute upper : Integer[0..1];
        attribute isOrdered : Boolean;
        attribute isUnique : Boolean;
    }

    item def SourceExpression {
        doc /* An expression projected from the pinned OpenSysML model.
               The renderer evaluates support for the target language. */
        attribute form : SourceExpressionForm;
        attribute value : String[0..1];
        attribute typeIdentity : String;
        item operands : SourceExpression[*] ordered;
    }

    enum def SourceExpressionForm {
        doc /* The supported categories of resolved source expression facts. */
        enum literal;
        enum qualifiedReference;
        enum modelOperator;
    }

    item def GoModuleObservation {
        doc /* The repository provider resolves the nearest enclosing go.mod
               for the assessed package directory within the immutable scope.
               Its verified root and module path supply the import prefix.
               An unavailable result carries the attributable gap. */
        attribute packageDirectory : String;
        attribute status : GoModuleStatus;
        attribute root : String[0..1];
        attribute modulePath : String[0..1];
        attribute gap : String[0..1];
    }

    enum def GoModuleStatus {
        doc /* Whether the authorized snapshot supplies the module identity. */
        enum resolved;
        enum unavailable;
    }
}

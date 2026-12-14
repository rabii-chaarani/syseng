package SysengUC05Emission {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengUC05Evidence::SourceEmission;
    private import SysengWorkflowContracts::SourceFile;

    calc def SourceEmissionFault {
        doc /* Report an emitter failure or a mismatch with the assessed paths. */
        in attribute paths : String[*] ordered nonunique;
        in item emission : SourceEmission[0..1];
        return attribute fault : String[0..1] =
            if emission->isEmpty() ? "source emission is missing"
            else if emission.failure->notEmpty() ? emission.failure
            else if paths->size() == emission.files->size() and paths->forAll {
                in path : String;
                emission.files->select { in file : SourceFile; file.path == path }->size() == 1 }
            and emission.files->forAll {
                in file : SourceFile; paths->select { in path : String; path == file.path }->size() == 1 }
            ? () else "emitted files do not match assessed paths";
    }
}

// rea decompile_all
// name: main.(*deadlineWriter).Write
// address: 0x6e2700
// body: available
// range: 0x6e2700-0x6e27b4 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___deadlineWriter__Write(main_deadlineWriter *w,__uint8 p,int ~r0,error ~r1)

{
  time_Duration d;
  int extraout_RAX;
  undefined8 in_RCX;
  void *unaff_RBP;
  undefined8 in_RDI;
  int unaff_R14;
  time_Time ~r0_00;
  undefined1 uStack0000000000000000;
  time_Time in_stack_ffffffffffffffd8;
  undefined1 in_stack_fffffffffffffff0 [16];
  error ~r0_01;
  
  while (~r0_01.tab = in_stack_fffffffffffffff0._0_8_,
        &uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    in_stack_fffffffffffffff0._8_8_ = 0x6e279c;
    in_stack_fffffffffffffff0._0_8_ = ~r0_01.tab;
    runtime_morestack_noctxt();
  }
  ~r0_01.data = unaff_RBP;
                    /* Unresolved local var: error err@[???] */
  time_Now(in_stack_ffffffffffffffd8);
  ~r0_00.loc = _uStack0000000000000000;
  ~r0_00.wall = (uint64)~r0_01.tab;
  ~r0_00.ext = (int64)~r0_01.data;
  time_Time_Add(in_stack_ffffffffffffffd8,d,~r0_00);
  main___deadlineWriter__SetWriteDeadline(w,in_stack_ffffffffffffffd8,~r0_01);
  if (extraout_RAX == 0) {
    (*(code *)((w->writer).tab)->Fun[0])((w->writer).data,~r0,in_RCX,in_RDI);
    return;
  }
  return;
}


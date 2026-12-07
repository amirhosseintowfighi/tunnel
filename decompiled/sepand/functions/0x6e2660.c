// rea decompile_all
// name: main.(*deadlineWriter).Flush
// address: 0x6e2660
// body: available
// range: 0x6e2660-0x6e26e7 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___deadlineWriter__Flush(main_deadlineWriter *w,error ~r0)

{
  time_Time ~r0_00;
  time_Time t;
  time_Time t_00;
  time_Time t_01;
  time_Duration d;
  int extraout_RAX;
  int extraout_RAX_00;
  void *unaff_RBP;
  int unaff_R14;
  time_Time ~r0_01;
  undefined1 uStack0000000000000000;
  error in_stack_ffffffffffffffd8;
  time_Location *in_stack_ffffffffffffffe8;
  undefined1 in_stack_fffffffffffffff0 [16];
  error ~r0_02;
  
  while (~r0_02.tab = in_stack_fffffffffffffff0._0_8_,
        &uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    in_stack_fffffffffffffff0._8_8_ = 0x6e26de;
    in_stack_fffffffffffffff0._0_8_ = ~r0_02.tab;
    runtime_morestack_noctxt();
  }
  ~r0_02.data = unaff_RBP;
  ~r0_00.loc = in_stack_ffffffffffffffe8;
  ~r0_00.wall = (uint64)in_stack_ffffffffffffffd8.tab;
  ~r0_00.ext = (int64)in_stack_ffffffffffffffd8.data;
                    /* Unresolved local var: error err@[???] */
  time_Now(~r0_00);
  t.loc = in_stack_ffffffffffffffe8;
  t.wall = (uint64)in_stack_ffffffffffffffd8.tab;
  t.ext = (int64)in_stack_ffffffffffffffd8.data;
  ~r0_01.loc = _uStack0000000000000000;
  ~r0_01.wall = (uint64)~r0_02.tab;
  ~r0_01.ext = (int64)~r0_02.data;
  time_Time_Add(t,d,~r0_01);
  t_00.loc = in_stack_ffffffffffffffe8;
  t_00.wall = (uint64)in_stack_ffffffffffffffd8.tab;
  t_00.ext = (int64)in_stack_ffffffffffffffd8.data;
  main___deadlineWriter__SetWriteDeadline(w,t_00,~r0_02);
  if (extraout_RAX != 0) {
    return;
  }
                    /* Unresolved local var: error err@[???] */
  net_http___ResponseController__Flush(w->controller,in_stack_ffffffffffffffd8);
  if (extraout_RAX_00 == 0) {
    t_01.loc = in_stack_ffffffffffffffe8;
    t_01.wall = (uint64)in_stack_ffffffffffffffd8.tab;
    t_01.ext = (int64)in_stack_ffffffffffffffd8.data;
    main___deadlineWriter__SetWriteDeadline(w,t_01,~r0_02);
    return;
  }
  return;
}


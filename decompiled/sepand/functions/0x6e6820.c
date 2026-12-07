// rea decompile_all
// name: main.(*NativeServer).attachLane.func2.1
// address: 0x6e6820
// body: available
// range: 0x6e6820-0x6e68a4 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Unknown calling convention -- yet parameter storage is locked */

void main___NativeServer__attachLane_func2_1(void)

{
  internal_sync_Mutex *m;
  int unaff_RDX;
  sdword sVar1;
  int unaff_R14;
  bool bVar2;
  undefined1 uStack0000000000000000;
  
                    /* Unresolved local var: main.priorityConnection * state@[???]
                       Unresolved local var: main.NativeServer * n@[???]
                       Unresolved local var: int lane@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack();
  }
  m = *(internal_sync_Mutex **)(unaff_RDX + 0x18);
  (**(code **)(*(int *)(*(int *)(unaff_RDX + 8) + 0x1b0) + 0x28))
            (*(undefined8 *)(*(int *)(unaff_RDX + 8) + 0x1b8),*(undefined8 *)(unaff_RDX + 0x10));
  LOCK();
  bVar2 = m->state == 0;
  if (bVar2) {
    m->state = 1;
  }
  UNLOCK();
  if (!bVar2) {
    internal_sync___Mutex__lockSlow(m);
  }
  *(undefined1 *)&m[6].state = 0;
                    /* Unresolved local var: int32 new@[???] */
  LOCK();
  sVar1 = m->state;
  m->state = m->state + -1;
  UNLOCK();
  sVar1 = sVar1 + -1;
  if (sVar1 != 0) {
    internal_sync___Mutex__unlockSlow(m,sVar1);
  }
  return;
}


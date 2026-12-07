// rea decompile_all
// name: main.(*PoolRouter).Close.func1
// address: 0x6e59c0
// body: available
// range: 0x6e59c0-0x6e5ae9 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Unknown calling convention -- yet parameter storage is locked */

void main___PoolRouter__Close_func1(void)

{
  internal_sync_Mutex *m;
  internal_sync_Mutex iVar1;
  internal_sync_Mutex extraout_RAX;
  int iVar2;
  internal_sync_Mutex extraout_RAX_00;
  internal_sync_Mutex *extraout_RCX;
  internal_sync_Mutex *extraout_RCX_00;
  internal_sync_Mutex *piVar3;
  int unaff_RDX;
  sdword sVar4;
  internal_sync_Mutex extraout_RBX;
  internal_sync_Mutex extraout_RBX_00;
  internal_sync_Mutex iVar5;
  internal_sync_Mutex extraout_RBX_01;
  internal_sync_Mutex extraout_RBX_02;
  internal_sync_Mutex iVar6;
  internal_sync_Mutex *extraout_R11;
  internal_sync_Mutex *extraout_R11_00;
  int unaff_R14;
  bool bVar7;
  undefined1 uStack0000000000000000;
  error in_stack_ffffffffffffffc8;
  
                    /* Unresolved local var: main.PoolRouter * p@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack();
  }
  m = *(internal_sync_Mutex **)(unaff_RDX + 8);
  LOCK();
  bVar7 = m->state == 0;
  if (bVar7) {
    m->state = 1;
  }
  UNLOCK();
  if (!bVar7) {
    internal_sync___Mutex__lockSlow(m);
  }
  *(undefined1 *)&m[5].state = 1;
                    /* Unresolved local var: int32 new@[???] */
  LOCK();
  sVar4 = m->state;
  m->state = m->state + -1;
  UNLOCK();
  sVar4 = sVar4 + -1;
  if (sVar4 != 0) {
    internal_sync___Mutex__unlockSlow(m,sVar4);
  }
  piVar3 = m;
  if (m[1] != (internal_sync_Mutex)0x0) {
    os___file__close(*(os_file **)m[1],in_stack_ffffffffffffffc8);
    m[10] = extraout_RAX;
    iVar5 = extraout_RBX;
    if (runtime_writeBarrier._0_4_ != 0) {
      iVar5 = m[0xb];
      runtime_gcWriteBarrier2();
      *extraout_R11 = extraout_RBX_00;
      extraout_R11[1] = iVar5;
      piVar3 = extraout_RCX;
      iVar5 = extraout_RBX_00;
    }
    piVar3[0xb] = iVar5;
  }
                    /* Unresolved local var: main.Router * r@[???] */
  iVar5 = piVar3[2];
  iVar1 = piVar3[3];
  for (iVar2 = 0; iVar2 < (int)iVar1; iVar2 = iVar2 + 1) {
                    /* Unresolved local var: error err@[???] */
    main___Router__Close(*(main_Router **)((int)iVar5 + iVar2 * 8),in_stack_ffffffffffffffc8);
    if (extraout_RAX_00 == (internal_sync_Mutex)0x0) {
      piVar3 = m;
    }
    else {
      piVar3 = m;
      if (m[10] == (internal_sync_Mutex)0x0) {
        m[10] = extraout_RAX_00;
        iVar6 = extraout_RBX_01;
        if (runtime_writeBarrier._0_4_ != 0) {
          iVar6 = m[0xb];
          runtime_gcWriteBarrier2();
          *extraout_R11_00 = extraout_RBX_02;
          extraout_R11_00[1] = iVar6;
          piVar3 = extraout_RCX_00;
          iVar6 = extraout_RBX_02;
        }
        piVar3[0xb] = iVar6;
      }
    }
  }
  sync___WaitGroup__Wait((sync_WaitGroup *)(piVar3 + 6));
  return;
}

